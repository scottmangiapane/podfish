package commands

import (
	"context"
	"errors"
	"fmt"

	"podfish/api/feeds"
)

func (c *Commands) changeFeed(ctx context.Context, name, rss string) error {
	podcast, err := c.findPodcast(name)
	if err != nil {
		return err
	}
	change, err := c.Feeds.PrepareChange(ctx, *podcast, rss)
	if errors.Is(err, feeds.ErrDuplicateSaved) {
		return fmt.Errorf("that address belongs to %q, which has episodes that are saved on the server. "+
			"To replace it, delete them on the Storage page first", change.Duplicate.Title)
	}
	if err != nil {
		return err
	}

	c.print("The new feed is %q and has %s.", change.Title, plural(change.Episodes, "episode"))
	c.print("%q has %d of them already. It also has %d that aren't in the new feed, which it will keep.",
		podcast.Title, change.Matched, change.Missing)
	if change.Matched == 0 {
		c.print("None of them match, so this may be a different podcast.")
	}
	if change.Duplicate != nil {
		subscribers, err := c.count("subscriptions", change.Duplicate.PodcastID)
		if err != nil {
			return err
		}
		c.print("\nThat address already belongs to %q, which has %s. It will be deleted, and they will be subscribed "+
			"to this one instead. What they listened to or queued there will be lost.",
			change.Duplicate.Title, plural(subscribers, "subscriber"))
	}
	if !c.confirm(ctx, fmt.Sprintf("\nUse the new feed for %q?", podcast.Title)) {
		return errors.New("nothing was changed")
	}
	if err := c.Feeds.ApplyChange(change); err != nil {
		return err
	}
	c.print("Done. New episodes will show up soon.")
	return nil
}
