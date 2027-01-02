// Package archive is the format for moving podcasts between Podfish and other
// apps. It's explained in docs/archives.md.
package archive

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"
)

const (
	FileName = "podfish.json"
	Version  = 1
)

// Archive is a podcast with its episodes. Paths are inside of its folder.
type Archive struct {
	Version  int       `json:"version"`
	Podcast  Podcast   `json:"podcast"`
	Episodes []Episode `json:"episodes"`
}

type Podcast struct {
	Title       string  `json:"title"`
	RSS         *string `json:"rss"` // nil if it's unknown
	CheckFeed   *bool   `json:"check_feed,omitempty"`
	Author      string  `json:"author,omitempty"`
	Description string  `json:"description,omitempty"` // HTML
	Cover       string  `json:"cover,omitempty"`
}

type Episode struct {
	File        string  `json:"file"`
	Title       string  `json:"title"`
	Published   *string `json:"published"` // nil if it's unknown
	GUID        string  `json:"guid,omitempty"`
	Duration    int     `json:"duration,omitempty"` // in seconds
	Description string  `json:"description,omitempty"`
	Image       string  `json:"image,omitempty"`
}

// Encode is for people to read too, so links aren't escaped.
func Encode(archive Archive) ([]byte, error) {
	var out bytes.Buffer
	encoder := json.NewEncoder(&out)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	err := encoder.Encode(archive)
	return out.Bytes(), err
}

// Decode is strict, because a misspelled field would otherwise be lost quietly.
func Decode(data []byte) (*Archive, error) {
	var archive Archive
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&archive); err != nil {
		return nil, fmt.Errorf("%s isn't valid: %s", FileName, strings.TrimPrefix(err.Error(), "json: "))
	}
	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("%s has something after the end", FileName)
	}
	if archive.Version != Version {
		return nil, fmt.Errorf("version is %d, but this only reads %d", archive.Version, Version)
	}

	// Leaving these out is a mistake, but null says that they're unknown.
	var given struct {
		Podcast  map[string]json.RawMessage
		Episodes []map[string]json.RawMessage
	}
	if err := json.Unmarshal(data, &given); err != nil {
		return nil, err
	}
	if _, ok := given.Podcast["rss"]; !ok {
		return nil, errors.New(`podcast has no "rss". If the address is unknown, set it to null`)
	}
	for i, episode := range given.Episodes {
		if _, ok := episode["published"]; !ok {
			return nil, fmt.Errorf(`episode %d (%q) has no "published". If the date is unknown, set it to null`, i+1, archive.Episodes[i].Title)
		}
	}
	return &archive, nil
}

// ParseDate reads a time with a time zone, or only a day. Noon is on the same day
// almost everywhere, while midnight would show up as the day before in America.
func ParseDate(text string) (time.Time, error) {
	if date, err := time.Parse(time.RFC3339, text); err == nil {
		return date.UTC(), nil
	}
	if day, err := time.Parse(time.DateOnly, text); err == nil {
		return day.Add(12 * time.Hour), nil
	}
	return time.Time{}, fmt.Errorf("%q isn't a date. Use 2026-01-31T09:00:00Z, or only the day if that's all you know", text)
}
