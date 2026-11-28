package main

import (
	"bytes"
	"net/http"
	"testing"
)

func TestValidateFetchedAudioHash(t *testing.T) {
	body := []byte("audio-data")
	headers := http.Header{}
	headers.Set(audioHashAlgorithmHeader, audioHashAlgorithm)
	headers.Set(audioHashHeader, computeAudioHash(body))

	if err := validateFetchedAudioHash(headers, body); err != nil {
		t.Fatalf("validateFetchedAudioHash returned error: %v", err)
	}
}

func TestValidateFetchedAudioHashMismatch(t *testing.T) {
	body := []byte("audio-data")
	headers := http.Header{}
	headers.Set(audioHashHeader, "broken")

	if err := validateFetchedAudioHash(headers, body); err == nil {
		t.Fatal("expected hash mismatch error")
	}
}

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

func TestTrimPCMS16LERemovesLeadingAndTrailingSilence(t *testing.T) {
	const silence = 4
	const signal = 6
	data := make([]byte, (silence+signal+silence)*2)
	for i := 0; i < signal; i++ {
		value := int16(1000)
		data[(silence+i)*2] = byte(value)
		data[(silence+i)*2+1] = byte(value >> 8)
	}

	trimmed := trimPCMS16LE(data, 200, silence)
	if len(trimmed) != signal*2 {
		t.Fatalf("trimmed PCM length = %d, want %d", len(trimmed), signal*2)
	}
	for i := 0; i < signal; i++ {
		if got := int16(trimmed[i*2]) | int16(trimmed[i*2+1])<<8; got != 1000 {
			t.Fatalf("trimmed sample %d = %d, want 1000", i, got)
		}
	}
}

func TestTrimPCMS16LEKeepsAllSilence(t *testing.T) {
	data := make([]byte, 12)
	trimmed := trimPCMS16LE(data, 200, 3)
	if len(trimmed) != len(data) {
		t.Fatalf("all-silence PCM length = %d, want %d", len(trimmed), len(data))
	}
}

func TestTrimPCMS16LEPreservesNegativeFullScaleSamples(t *testing.T) {
	// Two silent samples, then -32768, 1000, -32768, then silence.
	// Taking abs(-32768) in int16 overflows and would crop real audio.
	data := []byte{0, 0, 0, 0, 0, 128, 232, 3, 0, 128, 0, 0, 0, 0}
	got := trimPCMS16LE(data, 200, 2)
	if !bytes.Equal(got, data[4:10]) {
		t.Fatalf("full-scale audio was cropped: %v", got)
	}
}

func TestCachedAudioIntegrity(t *testing.T) {
	body := []byte("verified-audio")
	valid := CachedAudio{Audio: body, Size: len(body), Hash: computeAudioHash(body), HashAlg: audioHashAlgorithm}
	if !isCachedAudioValid(valid) {
		t.Fatal("valid cache entry rejected")
	}
	for _, mutate := range []func(*CachedAudio){
		func(c *CachedAudio) { c.Audio = []byte("corrupted") },
		func(c *CachedAudio) { c.Size++ },
		func(c *CachedAudio) { c.Hash = "" },
		func(c *CachedAudio) { c.HashAlg = "unsupported" },
	} {
		corrupted := valid
		mutate(&corrupted)
		if isCachedAudioValid(corrupted) {
			t.Fatalf("corrupted cache entry accepted: %+v", corrupted)
		}
	}
}
