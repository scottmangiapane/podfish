package commands

import (
	"fmt"
	"os"
)

// changeCover is for podcasts that can't get a better one from their feed.
func (c *Commands) changeCover(name, path string) error {
	podcast, err := c.findPodcast(name)
	if err != nil {
		return err
	}
	if podcast.CheckFeed {
		return fmt.Errorf("%q gets its cover from its feed. To use another one, choose \"Stop checking this feed\" in its options first", podcast.Title)
	}
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()
	url, extension, err := c.Covers.Import("", file)
	if err != nil {
		return fmt.Errorf("that file can't be used as an image: %w", err)
	}
	if err := c.DB.Model(podcast).Update("image_url", url).Error; err != nil {
		return err
	}
	podcast.ImageURL = url
	if err := c.Library.AdoptCover(podcast, file, extension); err != nil {
		return err
	}
	if err := c.Library.UpdateDetails(podcast.PodcastID); err != nil {
		return err
	}
	c.print("Changed the cover of %q.", podcast.Title)
	return nil
}
