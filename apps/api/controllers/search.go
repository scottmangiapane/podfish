package controllers

import (
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
	"gorm.io/gorm"
)

// findTitles returns the first episodes whose title has all of the words, in any order.
// It doesn't use SQL because SQLite only ignores the case of English letters.
func findTitles(query *gorm.DB, words []string, limit int) ([]string, error) {
	rows, err := query.Select("episodes.episode_id, episodes.title").Rows()
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	ids := []string{}
	for len(ids) < limit && rows.Next() {
		var id, title string
		if err := rows.Scan(&id, &title); err != nil {
			return nil, err
		}
		if containsAll(simplify(title), words) {
			ids = append(ids, id)
		}
	}
	return ids, rows.Err()
}

func containsAll(text string, words []string) bool {
	for _, word := range words {
		if !strings.Contains(text, word) {
			return false
		}
	}
	return true
}

// simplify removes accents and capitals, so that "beyonce" finds "Beyoncé".
func simplify(text string) string {
	return strings.Map(func(r rune) rune {
		if unicode.Is(unicode.Mn, r) {
			return -1
		}
		return unicode.ToLower(r)
	}, norm.NFD.String(text))
}
