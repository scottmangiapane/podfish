package archive

import (
	"os"
	"strings"
	"testing"
	"time"
)

func TestExampleInTheDocs(t *testing.T) {
	page, err := os.ReadFile("../../../docs/archives.md")
	if err != nil {
		t.Fatal(err)
	}
	_, rest, _ := strings.Cut(string(page), "```json\n")
	example, _, _ := strings.Cut(rest, "```")
	archive, err := Decode([]byte(example))
	if err != nil {
		t.Fatal(err)
	}
	if len(archive.Episodes) != 2 {
		t.Errorf("got %+v", archive)
	}
	for _, episode := range archive.Episodes {
		if _, err := ParseDate(*episode.Published); err != nil {
			t.Error(err)
		}
	}
	// Writing it gives the same thing back.
	if got, err := Encode(*archive); err != nil || string(got) != example {
		t.Errorf("got %s, %v", got, err)
	}
}

func TestParseDate(t *testing.T) {
	for text, want := range map[string]string{
		"2015-03-04":                "2015-03-04T12:00:00Z",
		"2015-03-04T22:00:00-05:00": "2015-03-05T03:00:00Z",
		"2015-03-04T22:00:00":       "",
		"March 4, 2015":             "",
	} {
		got := ""
		if date, err := ParseDate(text); err == nil {
			got = date.Format(time.RFC3339)
		}
		if got != want {
			t.Errorf("%s: got %q, want %q", text, got, want)
		}
	}
}
