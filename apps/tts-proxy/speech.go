package main

import (
	"strings"
	"unicode"
)

type speechSegment struct {
	Text string
	Tag  string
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

func resolveSegmentVoice(tag string, voice string) string {
	if strings.TrimSpace(voice) != "" {
		return voice
	}
	if tag == "dialogue" {
		return defaultDialogueVoice
	}
	return defaultNarrationVoice
}
