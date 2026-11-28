package main

import (
	"net/http/httptest"
	"testing"
)

func TestSplitSpeechSegments(t *testing.T) {
	segments := splitSpeechSegments("旁白“对话”结尾。")
	if len(segments) != 3 {
		t.Fatalf("expected 3 segments, got %d", len(segments))
	}

	if segments[0].Tag != "narration" || segments[0].Text != "旁白" {
		t.Fatalf("unexpected first segment: %#v", segments[0])
	}
	if segments[1].Tag != "dialogue" || segments[1].Text != "对话" {
		t.Fatalf("unexpected second segment: %#v", segments[1])
	}
	if segments[2].Tag != "narration" || segments[2].Text != "结尾。" {
		t.Fatalf("unexpected third segment: %#v", segments[2])
	}
}

func TestHasSynthesizableContent(t *testing.T) {
	testCases := []struct {
		text string
		want bool
	}{
		{text: "", want: false},
		{text: "...", want: false},
		{text: "！@#￥%", want: false},
		{text: "测试", want: true},
		{text: "abc", want: true},
		{text: "123", want: true},
		{text: "标点，和文本。", want: true},
	}

	for _, tc := range testCases {
		if got := hasSynthesizableContent(tc.text); got != tc.want {
			t.Fatalf("hasSynthesizableContent(%q) = %v, want %v", tc.text, got, tc.want)
		}
	}
}

func TestSpeedToRate(t *testing.T) {
	if got := speedToRate(1.2); got != "+20%" {
		t.Fatalf("speedToRate(1.2) = %q, want %q", got, "+20%")
	}
	if got := speedToRate(0.85); got != "-15%" {
		t.Fatalf("speedToRate(0.85) = %q, want %q", got, "-15%")
	}
}

func TestParseSpeedRejectsNonFiniteValues(t *testing.T) {
	for _, raw := range []string{"NaN", "+Inf", "-Inf"} {
		if _, err := parseSpeed(raw); err == nil {
			t.Fatalf("parseSpeed(%q) accepted a non-finite value", raw)
		}
	}
}

func TestNormalizedFormat(t *testing.T) {
	if got := normalizedFormat(""); got != "wav" {
		t.Fatalf("normalizedFormat(\"\") = %q, want %q", got, "wav")
	}
	if got := normalizedFormat("MP3"); got != "mp3" {
		t.Fatalf("normalizedFormat(\"MP3\") = %q, want %q", got, "mp3")
	}
}

func TestWriteAudioAddsHashHeaders(t *testing.T) {
	recorder := httptest.NewRecorder()
	body := []byte("audio-bytes")

	writeAudio(recorder, "mp3", body)

	if got := recorder.Header().Get(audioHashAlgorithmHeader); got != audioHashAlgorithm {
		t.Fatalf("audio hash algorithm = %q, want %q", got, audioHashAlgorithm)
	}
	if got := recorder.Header().Get(audioHashHeader); got != audioHash(body) {
		t.Fatalf("audio hash = %q, want %q", got, audioHash(body))
	}
	if got := recorder.Header().Get("Content-Length"); got != "11" {
		t.Fatalf("content length = %q, want %q", got, "11")
	}
}
