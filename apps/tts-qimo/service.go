package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/difyz9/edge-tts-go/pkg/communicate"
	edgevoices "github.com/difyz9/edge-tts-go/pkg/voices"
)

type speechSegment struct {
	Text string `json:"text"`
	Tag  string `json:"tag"`
}

type voiceResponse struct {
	Name        string `json:"name"`
	DisplayName string `json:"display_name"`
	Gender      string `json:"gender"`
	Locale      string `json:"locale"`
}

type audioCacheEntry struct {
	data      []byte
	createdAt time.Time
}

type audioCache struct {
	mu          sync.Mutex
	entries     []audioCacheEntry
	sizeLimit   int
	ttl         time.Duration
	currentSize int
}

func newAudioCache(sizeLimit int, ttl time.Duration) *audioCache {
	return &audioCache{
		entries:   make([]audioCacheEntry, 0),
		sizeLimit: sizeLimit,
		ttl:       ttl,
	}
}

func (c *audioCache) Add(segment []byte) {
	if len(segment) == 0 {
		return
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	now := time.Now()
	c.pruneLocked(now)

	for c.currentSize+len(segment) > c.sizeLimit && len(c.entries) > 0 {
		c.currentSize -= len(c.entries[0].data)
		c.entries = c.entries[1:]
	}

	c.entries = append(c.entries, audioCacheEntry{
		data:      append([]byte(nil), segment...),
		createdAt: now,
	})
	c.currentSize += len(segment)
}

func (c *audioCache) Segments() [][]byte {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.pruneLocked(time.Now())

	segments := make([][]byte, 0, len(c.entries))
	for _, entry := range c.entries {
		segments = append(segments, append([]byte(nil), entry.data...))
	}
	return segments
}

func (c *audioCache) pruneLocked(now time.Time) {
	if len(c.entries) == 0 {
		return
	}

	filtered := c.entries[:0]
	size := 0
	for _, entry := range c.entries {
		if now.Sub(entry.createdAt) > c.ttl {
			continue
		}
		filtered = append(filtered, entry)
		size += len(entry.data)
	}

	c.entries = filtered
	c.currentSize = size
}

type ttsClient struct {
	proxy          string
	connectTimeout time.Duration
	receiveTimeout time.Duration
}

func newTTSClient(cfg config) *ttsClient {
	return &ttsClient{
		proxy:          cfg.Proxy,
		connectTimeout: cfg.ConnectTimeout,
		receiveTimeout: cfg.ReceiveTimeout,
	}
}

func (c *ttsClient) Synthesize(ctx context.Context, text string, voice string, speed float64) ([]byte, error) {
	comm, err := communicate.NewCommunicate(
		text,
		voice,
		speedToRate(speed),
		"+0%",
		"+0Hz",
		c.proxy,
		int(c.connectTimeout.Seconds()),
		int(c.receiveTimeout.Seconds()),
	)
	if err != nil {
		return nil, err
	}

	chunks, errCh := comm.Stream(ctx)
	var audio bytes.Buffer

	for chunk := range chunks {
		if chunk.Type == "audio" {
			audio.Write(chunk.Data)
		}
	}

	if err := <-errCh; err != nil {
		return nil, err
	}

	if audio.Len() == 0 {
		return nil, errors.New("no audio received")
	}

	return audio.Bytes(), nil
}

func (c *ttsClient) ListChineseVoices(ctx context.Context) ([]voiceResponse, error) {
	voices, err := edgevoices.ListVoices(ctx, c.proxy)
	if err != nil {
		return nil, err
	}

	result := make([]voiceResponse, 0, len(voices))
	for _, voice := range voices {
		if !strings.HasPrefix(voice.Locale, "zh") {
			continue
		}

		name := voice.ShortName
		if name == "" {
			name = voice.Name
		}

		displayName := voice.FriendlyName
		if displayName == "" {
			displayName = voice.Name
		}
		if displayName == "" {
			displayName = name
		}

		result = append(result, voiceResponse{
			Name:        name,
			DisplayName: displayName,
			Gender:      voice.Gender,
			Locale:      voice.Locale,
		})
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].Name < result[j].Name
	})

	return result, nil
}

type server struct {
	cfg   config
	cache *audioCache
	tts   *ttsClient
}

func newServer(cfg config) *server {
	return &server{
		cfg:   cfg,
		cache: newAudioCache(cfg.CacheSizeLimit, cfg.CacheTTL),
		tts:   newTTSClient(cfg),
	}
}

func (s *server) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api", s.handleAPI)
	mux.HandleFunc("/segment", s.handleSegment)
	mux.HandleFunc("/audio", s.handleAudio)
	mux.HandleFunc("/voices", s.handleVoices)
	mux.HandleFunc("/test", s.handleTest)
	mux.HandleFunc("/healthz", s.handleHealth)
	return recoverMiddleware(loggingMiddleware(mux))
}

func (s *server) handleAPI(w http.ResponseWriter, r *http.Request) {
	text := r.URL.Query().Get("text")
	if text == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Missing 'text' parameter"})
		return
	}

	audioFormat := normalizedFormat(r.URL.Query().Get("format"))
	if err := validateFormat(audioFormat); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	if strings.TrimSpace(text) == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Empty text after decoding"})
		return
	}

	if !hasSynthesizableContent(text) {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "Text contains only symbols, cannot synthesize",
			"text":  text,
		})
		return
	}

	speed, err := parseSpeed(r.URL.Query().Get("speed"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	segments := splitSpeechSegments(text)
	audioSegments := s.synthesizeSegments(r.Context(), segments, speed, requestVoices{
		narration: r.URL.Query().Get("narr"),
		dialogue:  r.URL.Query().Get("dlg"),
		all:       r.URL.Query().Get("all"),
	})
	if len(audioSegments) == 0 {
		writeJSON(w, http.StatusNotFound, map[string]string{
			"error": "No audio generated",
			"text":  text,
		})
		return
	}

	for _, segment := range audioSegments {
		s.cache.Add(segment)
	}

	responseBody, err := renderAudio(audioFormat, audioSegments)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error":  "Internal server error",
			"detail": err.Error(),
		})
		return
	}

	writeAudio(w, audioFormat, responseBody)
}

func (s *server) handleAudio(w http.ResponseWriter, r *http.Request) {
	audioFormat := normalizedFormat(r.URL.Query().Get("format"))
	if err := validateFormat(audioFormat); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	segments := s.cache.Segments()
	if len(segments) == 0 {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "No audio generated yet"})
		return
	}

	responseBody, err := renderAudio(audioFormat, segments)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error":  "Internal server error",
			"detail": err.Error(),
		})
		return
	}

	writeAudio(w, audioFormat, responseBody)
}

func (s *server) handleSegment(w http.ResponseWriter, r *http.Request) {
	text := r.URL.Query().Get("text")
	if text == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Missing 'text' parameter"})
		return
	}

	audioFormat := normalizedFormat(r.URL.Query().Get("format"))
	if err := validateFormat(audioFormat); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	if strings.TrimSpace(text) == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Empty text after decoding"})
		return
	}

	if !hasSynthesizableContent(text) {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "Text contains only symbols, cannot synthesize",
			"text":  text,
		})
		return
	}

	speed, err := parseSpeed(r.URL.Query().Get("speed"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	voice := resolveSingleVoice(
		r.URL.Query().Get("voice"),
		r.URL.Query().Get("all"),
		r.URL.Query().Get("narr"),
		r.URL.Query().Get("dlg"),
	)

	ctx, cancel := context.WithTimeout(r.Context(), s.cfg.ReceiveTimeout+10*time.Second)
	defer cancel()

	audioSegment, err := s.tts.Synthesize(ctx, text, voice, speed)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error":  "Segment synthesis failed",
			"detail": err.Error(),
		})
		return
	}

	s.cache.Add(audioSegment)

	responseBody, err := renderAudio(audioFormat, [][]byte{audioSegment})
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error":  "Segment synthesis failed",
			"detail": err.Error(),
		})
		return
	}

	writeAudio(w, audioFormat, responseBody)
}

func (s *server) handleVoices(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()

	voices, err := s.tts.ListChineseVoices(ctx)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{
			"error":           "Failed to get voice list",
			"fallback_voices": []string{defaultNarrationVoice, defaultDialogueVoice},
		})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{"voices": voices})
}

func (s *server) handleTest(w http.ResponseWriter, r *http.Request) {
	audioFormat := normalizedFormat(r.URL.Query().Get("format"))
	if err := validateFormat(audioFormat); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	voice := strings.TrimSpace(r.URL.Query().Get("voice"))
	if voice == "" {
		voice = defaultNarrationVoice
	}

	text := r.URL.Query().Get("text")
	if strings.TrimSpace(text) == "" {
		text = "这是一个测试"
	}

	ctx, cancel := context.WithTimeout(r.Context(), s.cfg.ReceiveTimeout+10*time.Second)
	defer cancel()

	audioSegment, err := s.tts.Synthesize(ctx, text, voice, defaultSpeed)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error":  "Test synthesis failed",
			"detail": err.Error(),
		})
		return
	}

	responseBody, err := renderAudio(audioFormat, [][]byte{audioSegment})
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error":  "Test synthesis failed",
			"detail": err.Error(),
		})
		return
	}

	writeAudio(w, audioFormat, responseBody)
}

func (s *server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

type requestVoices struct {
	narration string
	dialogue  string
	all       string
}

func (s *server) synthesizeSegments(ctx context.Context, segments []speechSegment, speed float64, voices requestVoices) [][]byte {
	if len(segments) == 0 {
		return nil
	}

	results := make([][]byte, len(segments))
	sem := make(chan struct{}, s.cfg.MaxConcurrency)
	var wg sync.WaitGroup

	for i, segment := range segments {
		i := i
		segment := segment
		voiceName := resolveVoice(segment.Tag, voices)

		wg.Add(1)
		go func() {
			defer wg.Done()

			sem <- struct{}{}
			defer func() { <-sem }()

			synthCtx, cancel := context.WithTimeout(ctx, s.cfg.ReceiveTimeout+10*time.Second)
			defer cancel()

			audio, err := s.tts.Synthesize(synthCtx, segment.Text, voiceName, speed)
			if err != nil {
				log.Printf("segment synthesis failed tag=%s voice=%s text=%q err=%v", segment.Tag, voiceName, segment.Text, err)
				return
			}

			results[i] = audio
		}()
	}

	wg.Wait()

	audioSegments := make([][]byte, 0, len(results))
	for _, result := range results {
		if len(result) == 0 {
			continue
		}
		audioSegments = append(audioSegments, result)
	}

	return audioSegments
}

func resolveVoice(tag string, voices requestVoices) string {
	if strings.TrimSpace(voices.all) != "" {
		return voices.all
	}

	switch tag {
	case "dialogue":
		if strings.TrimSpace(voices.dialogue) != "" {
			return voices.dialogue
		}
		return defaultDialogueVoice
	default:
		if strings.TrimSpace(voices.narration) != "" {
			return voices.narration
		}
		return defaultNarrationVoice
	}
}

func resolveSingleVoice(candidates ...string) string {
	for _, candidate := range candidates {
		if strings.TrimSpace(candidate) != "" {
			return candidate
		}
	}
	return defaultNarrationVoice
}

func parseSpeed(raw string) (float64, error) {
	value := strings.TrimSpace(raw)
	if value == "" {
		return defaultSpeed, nil
	}

	parsed, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid speed value: %q", raw)
	}
	if parsed <= 0 {
		return 0, fmt.Errorf("speed must be greater than 0")
	}
	if math.IsNaN(parsed) || math.IsInf(parsed, 0) {
		return 0, fmt.Errorf("speed must be finite")
	}

	return parsed, nil
}

func speedToRate(speed float64) string {
	return fmt.Sprintf("%+.0f%%", speed*100-100)
}

func normalizedFormat(format string) string {
	value := strings.TrimSpace(strings.ToLower(format))
	if value == "" {
		return "wav"
	}
	return value
}

func splitSpeechSegments(text string) []speechSegment {
	result := make([]speechSegment, 0)
	var builder strings.Builder
	currentTag := "narration"

	flush := func(tag string) {
		chunk := strings.TrimSpace(builder.String())
		builder.Reset()

		if !hasSynthesizableContent(chunk) {
			return
		}

		result = append(result, speechSegment{
			Text: chunk,
			Tag:  tag,
		})
	}

	for _, char := range text {
		if char == '“' || char == '”' {
			flush(currentTag)
			if char == '“' {
				currentTag = "dialogue"
			} else {
				currentTag = "narration"
			}
			continue
		}
		builder.WriteRune(char)
	}

	flush(currentTag)
	return result
}

func hasSynthesizableContent(text string) bool {
	for _, char := range text {
		switch {
		case unicode.IsLetter(char):
			return true
		case unicode.IsDigit(char):
			return true
		case unicode.In(char, unicode.Han):
			return true
		}
	}
	return false
}

func writeAudio(w http.ResponseWriter, format string, body []byte) {
	w.Header().Set("Content-Type", formatMIMETypes[format])
	w.Header().Set("Content-Length", strconv.Itoa(len(body)))
	w.Header().Set(audioHashAlgorithmHeader, audioHashAlgorithm)
	w.Header().Set(audioHashHeader, audioHash(body))
	w.Header().Set("X-Audio-Duration", "0")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(body)
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s %s", r.Method, r.URL.RequestURI(), time.Since(start))
	})
}

func recoverMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if recovered := recover(); recovered != nil {
				log.Printf("panic recovered: %v", recovered)
				writeJSON(w, http.StatusInternalServerError, map[string]string{
					"error":  "Internal server error",
					"detail": fmt.Sprint(recovered),
				})
			}
		}()

		next.ServeHTTP(w, r)
	})
}
