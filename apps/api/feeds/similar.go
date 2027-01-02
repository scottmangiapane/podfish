package feeds

import (
	"strings"
	"time"
	"unicode"

	"golang.org/x/text/unicode/norm"

	"podfish/api/models"
)

// FindSimilar returns the episodes with the same title and date, for archives that
// don't have their IDs. The date can be a day off, because of time zones.
func FindSimilar(episodes []models.Episode, title string, publishedAt time.Time) []models.Episode {
	title = simplify(title)
	if title == "" {
		return nil
	}
	var near, exact []models.Episode
	for _, episode := range episodes {
		days := daysBetween(episode.PublishedAt, publishedAt)
		if days > 1 || simplify(episode.Title) != title {
			continue
		}
		near = append(near, episode)
		if days == 0 {
			exact = append(exact, episode)
		}
	}
	if len(exact) > 0 {
		return exact
	}
	return near
}

// daysBetween treats unknown dates, which are all in 1970, as the same day.
func daysBetween(a, b time.Time) int {
	if a.Year() <= 1970 && b.Year() <= 1970 {
		return 0
	}
	days := int(a.UTC().Truncate(24*time.Hour).Sub(b.UTC().Truncate(24*time.Hour)) / (24 * time.Hour))
	return max(days, -days)
}

// simplify only keeps letters and numbers, since file names can't have some symbols.
func simplify(title string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsNumber(r) {
			return unicode.ToLower(r)
		}
		return -1
	}, norm.NFKD.String(title))
}
