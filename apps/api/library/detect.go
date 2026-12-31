package library

import (
	"net/http"
	"strings"
)

// detectAudio goes by the contents, since servers often get the type wrong. It
// returns nothing for error pages and anything else that isn't audio.
func detectAudio(start []byte, claimed string) (contentType, extension string) {
	has := func(offset int, text string) bool {
		return len(start) >= offset+len(text) && string(start[offset:offset+len(text)]) == text
	}
	switch {
	case has(0, "ID3"):
		return "audio/mpeg", ".mp3"
	case has(4, "ftyp"):
		return "audio/mp4", ".m4a"
	case has(0, "OggS"):
		return "audio/ogg", ".ogg"
	case has(0, "fLaC"):
		return "audio/flac", ".flac"
	case has(0, "RIFF") && has(8, "WAVE"):
		return "audio/wav", ".wav"
	case len(start) > 1 && start[0] == 0xFF && start[1]&0xF6 == 0xF0:
		return "audio/aac", ".aac"
	case len(start) > 1 && start[0] == 0xFF && start[1]&0xE0 == 0xE0:
		return "audio/mpeg", ".mp3"
	}
	// Some MP3 files start with something else, which players skip.
	isMP3 := strings.HasPrefix(claimed, "audio/mpeg") || strings.HasPrefix(claimed, "audio/mp3")
	if isMP3 && http.DetectContentType(start) == "application/octet-stream" {
		return "audio/mpeg", ".mp3"
	}
	return "", ""
}
