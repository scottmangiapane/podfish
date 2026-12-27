package feeds

import (
	"context"
	"slices"

	"podfish/api/models"
)

const previewEpisodes = 10

type Preview struct {
	Title        string
	Author       string
	Description  string
	ImageURL     string
	EpisodeCount int
	Latest       []models.Episode // PublishedAt is zero if the feed has no usable date
}

// Preview reads a feed without saving anything.
func (s *Service) Preview(ctx context.Context, rss string) (*Preview, error) {
	rss, err := normalizeURL(rss)
	if err != nil {
		return nil, err
	}
	res, err := fetch(ctx, s.client, rss, "", "")
	if err != nil {
		return nil, err
	}
	feed, err := parse(res.body)
	if err != nil {
		return nil, err
	}
	latest := feed.episodes
	slices.SortStableFunc(latest, func(a, b models.Episode) int { return b.PublishedAt.Compare(a.PublishedAt) })
	return &Preview{
		Title:        feed.title,
		Author:       feed.author,
		Description:  feed.description,
		ImageURL:     feed.imageURL,
		EpisodeCount: len(feed.episodes),
		Latest:       latest[:min(len(latest), previewEpisodes)],
	}, nil
}
