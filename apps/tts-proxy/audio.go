package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const (
	backendAPIPath           = "/api"
	audioHashHeader          = "X-Audio-SHA256"
	audioHashAlgorithmHeader = "X-Audio-Hash-Algorithm"
	audioHashAlgorithm       = "sha256"
	defaultNarrationVoice    = "zh-CN-YunjianNeural"
	defaultDialogueVoice     = "zh-CN-XiaoyiNeural"
)

var proxyFormatMIMETypes = map[string]string{
	"mp3": "audio/mpeg",
	"wav": "audio/wav",
}

func ensureFFmpegAvailable(path string) error {
	binary := strings.TrimSpace(path)
	if binary == "" {
		return errors.New("ffmpeg_path is empty")
	}
	if _, err := exec.LookPath(binary); err != nil {
		return fmt.Errorf("ffmpeg not found: %w", err)
	}
	return nil
}

func computeAudioHash(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func validateFetchedAudioHash(header http.Header, body []byte) error {
	algorithm := strings.TrimSpace(header.Get(audioHashAlgorithmHeader))
	if algorithm == "" {
		algorithm = audioHashAlgorithm
	}
	if !strings.EqualFold(algorithm, audioHashAlgorithm) {
		return fmt.Errorf("unsupported audio hash algorithm: %s", algorithm)
	}

	expectedHash := strings.TrimSpace(header.Get(audioHashHeader))
	if expectedHash == "" {
		return errors.New("missing audio hash")
	}

	actualHash := computeAudioHash(body)
	if !strings.EqualFold(expectedHash, actualHash) {
		return fmt.Errorf("audio hash mismatch: expected %s, got %s", expectedHash, actualHash)
	}

	return nil
}

func buildAudioFromServer(server, text, speed, format, voice string, cfg *Config) ([]byte, string, error) {
	client := &http.Client{Timeout: time.Duration(cfg.Timeout) * time.Second}

	query := url.Values{}
	query.Set("text", text)
	query.Set("speed", speed)
	query.Set("format", format)
	if voice != "" {
		query.Set("all", voice)
	}

	requestURL := fmt.Sprintf("http://%s%s?%s", server, backendAPIPath, query.Encode())
	req, err := http.NewRequest("GET", requestURL, nil)
	if err != nil {
		return nil, "", fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("User-Agent", cfg.UserAgent)

	resp, err := client.Do(req)
	if err != nil {
		return nil, "", fmt.Errorf("request backend: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		message := strings.TrimSpace(string(body))
		if message == "" {
			message = http.StatusText(resp.StatusCode)
		}
		return nil, "", fmt.Errorf("backend status %d: %s", resp.StatusCode, message)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, "", fmt.Errorf("read backend audio: %w", err)
	}
	if len(body) == 0 {
		return nil, "", errors.New("backend audio is empty")
	}
	if err := validateFetchedAudioHash(resp.Header, body); err != nil {
		return nil, "", err
	}

	trimmed, err := trimSilence(cfg.FFmpegPath, body, format)
	if err != nil {
		return body, proxyFormatMIMETypes[format], nil
	}

	return trimmed, proxyFormatMIMETypes[format], nil
}

func trimSilence(ffmpegPath string, audio []byte, format string) ([]byte, error) {
	tempDir, err := os.MkdirTemp("", "tts-proxy-trim-")
	if err != nil {
		return nil, fmt.Errorf("create temp dir: %w", err)
	}
	defer os.RemoveAll(tempDir)

	inputPath := filepath.Join(tempDir, "input."+format)
	if err := os.WriteFile(inputPath, audio, 0600); err != nil {
		return nil, fmt.Errorf("write input: %w", err)
	}

	pcmPath := filepath.Join(tempDir, "raw.pcm")
	decodeCmd := exec.Command(ffmpegPath,
		"-nostdin", "-loglevel", "error", "-y",
		"-i", inputPath,
		"-f", "s16le", "-acodec", "pcm_s16le", "-ac", "1", "-ar", "24000",
		pcmPath,
	)
	var decodeStderr bytes.Buffer
	decodeCmd.Stderr = &decodeStderr
	if err := decodeCmd.Run(); err != nil {
		msg := strings.TrimSpace(decodeStderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return nil, fmt.Errorf("decode: %s", msg)
	}

	pcmData, err := os.ReadFile(pcmPath)
	if err != nil {
		return nil, fmt.Errorf("read pcm: %w", err)
	}
	if len(pcmData) < 2 {
		return nil, errors.New("pcm too short")
	}

	trimmed := trimPCMS16LE(pcmData, 200, 3600)
	if len(trimmed) == 0 {
		return nil, errors.New("all silence")
	}

	trimmedPath := filepath.Join(tempDir, "trimmed.pcm")
	if err := os.WriteFile(trimmedPath, trimmed, 0600); err != nil {
		return nil, fmt.Errorf("write trimmed pcm: %w", err)
	}

	outputPath := filepath.Join(tempDir, "output."+format)
	encodeArgs := []string{
		"-nostdin", "-loglevel", "error", "-y",
		"-f", "s16le", "-acodec", "pcm_s16le", "-ac", "1", "-ar", "24000",
		"-i", trimmedPath,
	}
	if format == "mp3" {
		encodeArgs = append(encodeArgs, "-c:a", "libmp3lame", "-q:a", "2")
	} else {
		encodeArgs = append(encodeArgs, "-c:a", "pcm_s16le")
	}
	encodeArgs = append(encodeArgs, outputPath)

	encodeCmd := exec.Command(ffmpegPath, encodeArgs...)
	var encodeStderr bytes.Buffer
	encodeCmd.Stderr = &encodeStderr
	if err := encodeCmd.Run(); err != nil {
		msg := strings.TrimSpace(encodeStderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return nil, fmt.Errorf("encode: %s", msg)
	}

	result, err := os.ReadFile(outputPath)
	if err != nil {
		return nil, fmt.Errorf("read output: %w", err)
	}
	if len(result) == 0 {
		return nil, errors.New("output empty")
	}

	return result, nil
}

func trimPCMS16LE(data []byte, threshold int16, minSilenceSamples int) []byte {
	if len(data) < 4 {
		return data
	}

	sampleCount := len(data) / 2
	samples := make([]int16, sampleCount)
	for i := range samples {
		samples[i] = int16(binary.LittleEndian.Uint16(data[i*2 : i*2+2]))
	}

	start := 0
	silentRun := 0
	for i := 0; i < len(samples); i++ {
		if absInt16(samples[i]) < int32(threshold) {
			silentRun++
		} else {
			if silentRun >= minSilenceSamples {
				start = i
			}
			break
		}
	}

	end := len(samples)
	silentRun = 0
	for i := len(samples) - 1; i >= start; i-- {
		if absInt16(samples[i]) < int32(threshold) {
			silentRun++
		} else {
			if silentRun >= minSilenceSamples {
				end = i + 1
			}
			break
		}
	}

	if start >= end {
		return data
	}

	return data[start*2 : end*2]
}

func absInt16(x int16) int32 {
	value := int32(x)
	if value < 0 {
		return -value
	}
	return value
}
