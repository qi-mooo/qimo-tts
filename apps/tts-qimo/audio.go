package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"io"

	"github.com/go-audio/audio"
	"github.com/go-audio/wav"
	mp3 "github.com/hajimehoshi/go-mp3"
)

var formatMIMETypes = map[string]string{
	"mp3": "audio/mpeg",
	"wav": "audio/wav",
}

const (
	audioHashHeader          = "X-Audio-SHA256"
	audioHashAlgorithmHeader = "X-Audio-Hash-Algorithm"
	audioHashAlgorithm       = "sha256"
)

func validateFormat(format string) error {
	if _, ok := formatMIMETypes[format]; !ok {
		return fmt.Errorf("invalid format. Supported formats: mp3, wav")
	}
	return nil
}

func renderAudio(format string, segments [][]byte) ([]byte, error) {
	if err := validateFormat(format); err != nil {
		return nil, err
	}

	if len(segments) == 0 {
		return nil, fmt.Errorf("no audio generated")
	}

	switch format {
	case "mp3":
		return concatMP3Segments(segments), nil
	case "wav":
		return encodeWAV(segments)
	default:
		return nil, fmt.Errorf("unsupported format: %s", format)
	}
}

func concatMP3Segments(segments [][]byte) []byte {
	totalSize := 0
	for _, segment := range segments {
		totalSize += len(segment)
	}

	joined := make([]byte, 0, totalSize)
	for _, segment := range segments {
		joined = append(joined, segment...)
	}
	return joined
}

func encodeWAV(segments [][]byte) ([]byte, error) {
	sampleRate, samples, err := decodeMP3SegmentsToMonoPCM(segments)
	if err != nil {
		return nil, err
	}

	writer := &memoryWriteSeeker{}
	encoder := wav.NewEncoder(writer, sampleRate, 16, 1, 1)
	if err := encoder.Write(&audio.IntBuffer{
		Format: &audio.Format{
			NumChannels: 1,
			SampleRate:  sampleRate,
		},
		Data:           samples,
		SourceBitDepth: 16,
	}); err != nil {
		return nil, err
	}
	if err := encoder.Close(); err != nil {
		return nil, err
	}

	return writer.Bytes(), nil
}

func decodeMP3SegmentsToMonoPCM(segments [][]byte) (int, []int, error) {
	sampleRate := 0
	samples := make([]int, 0)

	for index, segment := range segments {
		if len(segment) == 0 {
			continue
		}

		decoder, err := mp3.NewDecoder(bytes.NewReader(segment))
		if err != nil {
			return 0, nil, fmt.Errorf("decode mp3 segment %d: %w", index, err)
		}

		if sampleRate == 0 {
			sampleRate = decoder.SampleRate()
		} else if decoder.SampleRate() != sampleRate {
			return 0, nil, fmt.Errorf("inconsistent sample rate: got %d, want %d", decoder.SampleRate(), sampleRate)
		}

		decoded, err := io.ReadAll(decoder)
		if err != nil {
			return 0, nil, fmt.Errorf("read mp3 segment %d: %w", index, err)
		}
		if len(decoded)%4 != 0 {
			return 0, nil, fmt.Errorf("unexpected pcm byte length %d for segment %d", len(decoded), index)
		}

		for i := 0; i < len(decoded); i += 4 {
			left := int(int16(binary.LittleEndian.Uint16(decoded[i : i+2])))
			right := int(int16(binary.LittleEndian.Uint16(decoded[i+2 : i+4])))
			samples = append(samples, (left+right)/2)
		}
	}

	if sampleRate == 0 || len(samples) == 0 {
		return 0, nil, fmt.Errorf("no audio generated")
	}

	return sampleRate, samples, nil
}

type memoryWriteSeeker struct {
	buf []byte
	pos int64
}

func (m *memoryWriteSeeker) Write(p []byte) (int, error) {
	end := m.pos + int64(len(p))
	if end > int64(len(m.buf)) {
		growth := make([]byte, end-int64(len(m.buf)))
		m.buf = append(m.buf, growth...)
	}

	copy(m.buf[m.pos:end], p)
	m.pos = end
	return len(p), nil
}

func (m *memoryWriteSeeker) Seek(offset int64, whence int) (int64, error) {
	var next int64

	switch whence {
	case io.SeekStart:
		next = offset
	case io.SeekCurrent:
		next = m.pos + offset
	case io.SeekEnd:
		next = int64(len(m.buf)) + offset
	default:
		return 0, fmt.Errorf("invalid whence: %d", whence)
	}

	if next < 0 {
		return 0, fmt.Errorf("negative position")
	}

	m.pos = next
	return next, nil
}

func (m *memoryWriteSeeker) Bytes() []byte {
	return append([]byte(nil), m.buf...)
}

func audioHash(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}
