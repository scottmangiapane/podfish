package directory

import (
	"context"
	_ "embed"
	"encoding/json"
	"maps"
	"slices"
	"sync"
)

// Podcast Index leaves some out without saying so when it's asked for more than about 25.
const batchSize = 20

// Made by scripts/update-popular.mjs.
//
//go:embed popular.json
var popularJSON []byte

var popular = func() map[string][]string {
	var lists map[string][]struct {
		GUID string `json:"guid"`
	}
	if err := json.Unmarshal(popularJSON, &lists); err != nil {
		panic(err)
	}
	guids := map[string][]string{}
	for category, podcasts := range lists {
		for _, podcast := range podcasts {
			guids[category] = append(guids[category], podcast.GUID)
		}
	}
	return guids
}()

// Popular returns the podcasts that we list in a category, with the most popular first.
func (d *Directory) Popular(ctx context.Context, category string) ([]Podcast, error) {
	guids, ok := popular[category]
	if !ok {
		return nil, ErrNotFound
	}
	batches := slices.Collect(slices.Chunk(guids, batchSize))
	results, errs := make([][]feed, len(batches)), make([]error, len(batches))
	var wg sync.WaitGroup
	for i, batch := range batches {
		wg.Go(func() { results[i], errs[i] = d.byGUID(ctx, batch) })
	}
	wg.Wait()
	for _, err := range errs {
		if err != nil {
			return nil, err
		}
	}
	found := slices.Concat(results...)
	slices.SortStableFunc(found, func(a, b feed) int {
		return slices.Index(guids, a.GUID) - slices.Index(guids, b.GUID)
	})
	return usable(found), nil
}

// PopularCovers returns the URLs of the covers in every category. Unlike the rest,
// we keep copies of those.
func (d *Directory) PopularCovers(ctx context.Context) ([]string, error) {
	guids := slices.Concat(slices.Collect(maps.Values(popular))...)
	slices.Sort(guids)
	var urls []string
	for batch := range slices.Chunk(slices.Compact(guids), batchSize) {
		found, err := d.byGUID(ctx, batch)
		if err != nil {
			return nil, err
		}
		for _, podcast := range usable(found) {
			urls = append(urls, podcast.ImageURL)
		}
	}
	return urls, nil
}

func (d *Directory) byGUID(ctx context.Context, guids []string) ([]feed, error) {
	var res struct {
		Feeds []feed `json:"feeds"`
	}
	err := d.request(ctx, "/podcasts/batch/byguid", nil, guids, &res)
	return res.Feeds, err
}
