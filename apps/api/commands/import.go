package commands

import (
	"context"
	"fmt"

	"podfish/api/importer"
)

func (c *Commands) importFolder(ctx context.Context, folder string, checkOnly bool) error {
	folders, err := importer.FindFolders(folder)
	if err != nil {
		return err
	}
	worker := c.importer()
	failed := 0
	for i, folder := range folders {
		if i > 0 {
			c.print("")
		}
		plan, err := worker.Plan(ctx, folder)
		if err != nil {
			return fmt.Errorf("%s: %w", folder, err)
		}
		c.describe(plan, checkOnly)
		if len(plan.Problems) > 0 {
			failed++
			continue
		}
		if checkOnly {
			continue
		}
		total := 0
		for _, episode := range plan.Episodes {
			if episode.Skip == "" {
				total++
			}
		}
		err = worker.Import(ctx, plan, func(done int, title string) { c.print("  %d of %d: %s", done, total, title) })
		if err != nil {
			return fmt.Errorf("%s stopped, and can be continued by running this again: %w", plan.Title, err)
		}
		subscribers, err := c.count("subscriptions", plan.Podcast.PodcastID)
		if err != nil {
			return err
		}
		c.print("Imported %s.", plural(total, "episode"))
		if subscribers == 0 {
			c.print("Nobody is subscribed to it yet. To change that, use: subscribe <username> %s", plan.Podcast.PodcastID)
		}
	}
	if failed > 0 {
		return fmt.Errorf("%d of %s can't be imported until that's fixed. The format is explained in docs/archives.md", failed, plural(len(folders), "podcast"))
	}
	return nil
}

func (c *Commands) describe(plan *importer.Plan, withEpisodes bool) {
	title := plan.Title
	if title == "" {
		title = plan.Folder
	}
	c.print("%s", title)
	if len(plan.Problems) > 0 {
		for _, problem := range plan.Problems {
			c.print("  Problem: %s", problem)
		}
		return
	}
	if plan.Podcast == nil {
		c.print("  This podcast is new.")
	} else {
		c.print("  This adds to the podcast that's already in Podfish.")
	}
	counts := map[string]int{}
	for _, episode := range plan.Episodes {
		status := "new"
		if episode.Skip != "" {
			status = "skipped"
		} else if episode.Match != nil {
			status = "known"
		}
		counts[status]++
		if withEpisodes {
			detail := ""
			if episode.Skip != "" {
				detail = ": " + episode.Skip
			} else if episode.Match != nil && episode.Match.Title != episode.Title {
				detail = fmt.Sprintf(": %q", episode.Match.Title)
			}
			c.print("  %-8s%s%s", status, episode.File, detail)
		}
	}
	for _, note := range plan.Notes {
		c.print("  Check this: %s", note)
	}
	c.print("  %d new, %d that Podfish knows but hasn't saved, %d skipped", counts["new"], counts["known"], counts["skipped"])
}

func (c *Commands) importer() *importer.Importer {
	return &importer.Importer{Covers: c.Covers, DB: c.DB, Feeds: c.Feeds, Library: c.Library}
}
