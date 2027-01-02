// Package commands is for what admins do from a terminal instead of the app.
package commands

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"strings"

	"gorm.io/gorm"

	"podfish/api/config"
	"podfish/api/covers"
	"podfish/api/feeds"
	"podfish/api/library"
	"podfish/api/models"
)

const usage = `commands:
  change-cover <podcast> <image>        use an image file as a podcast's cover
  change-feed <podcast> <address>       use a new address for a podcast's feed
  import [--check] <folder>             import podcasts, or only check them
  reset-password <username>             make a link for choosing a new password
  subscribe <username> <podcast>        subscribe someone to a podcast
A podcast can be its title or its ID`

// Commands has everything that a command may need.
type Commands struct {
	Config  config.Config
	Covers  *covers.Store
	DB      *gorm.DB
	Feeds   *feeds.Service
	In      io.Reader
	Library *library.Library
	Out     io.Writer
}

func (c *Commands) Run(ctx context.Context, args []string) error {
	switch name, args := args[0], args[1:]; {
	case name == "change-cover" && len(args) == 2:
		return c.changeCover(args[0], args[1])
	case name == "change-feed" && len(args) == 2:
		return c.changeFeed(ctx, args[0], args[1])
	case name == "import" && len(args) == 1 && args[0] != "--check":
		return c.importFolder(ctx, args[0], false)
	case name == "import" && len(args) == 2 && args[0] == "--check":
		return c.importFolder(ctx, args[1], true)
	case name == "reset-password" && len(args) == 1:
		return c.resetPassword(args[0])
	case name == "subscribe" && len(args) == 2:
		return c.subscribe(args[0], args[1])
	}
	return errors.New(usage)
}

func (c *Commands) print(format string, args ...any) { fmt.Fprintf(c.Out, format+"\n", args...) }

// confirm takes anything but a clear yes as a no, including when nobody can answer.
func (c *Commands) confirm(ctx context.Context, question string) bool {
	fmt.Fprintf(c.Out, "%s [y/N] ", question)
	answers := make(chan string, 1)
	go func() {
		answer, _ := bufio.NewReader(c.In).ReadString('\n')
		answers <- strings.ToLower(strings.TrimSpace(answer))
	}()
	select {
	case <-ctx.Done(): // Such as with Ctrl+C.
		return false
	case answer := <-answers:
		return answer == "y" || answer == "yes"
	}
}

func (c *Commands) findUser(username string) (*models.User, error) {
	var user models.User
	err := c.DB.First(&user, "username = ?", strings.ToLower(username)).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, fmt.Errorf("no user named %q", username)
	}
	return &user, err
}

// findPodcast asks for an ID if several have the same title.
func (c *Commands) findPodcast(name string) (*models.Podcast, error) {
	var found []models.Podcast
	err := c.DB.Order("created_at").Find(&found, "podcast_id = ? OR LOWER(title) = LOWER(?)", name, name).Error
	if err != nil {
		return nil, err
	}
	switch len(found) {
	case 0:
		return nil, fmt.Errorf("no podcast named %q", name)
	case 1:
		return &found[0], nil
	}
	c.print("Several podcasts are named %q:", name)
	for _, podcast := range found {
		episodes, err := c.count("episodes", podcast.PodcastID)
		if err != nil {
			return nil, err
		}
		subscribers, err := c.count("subscriptions", podcast.PodcastID)
		if err != nil {
			return nil, err
		}
		c.print("  %s  %s, %s, added %s", podcast.PodcastID, plural(episodes, "episode"), plural(subscribers, "subscriber"),
			podcast.CreatedAt.Format("2006-01-02"))
	}
	return nil, errors.New("use the ID of the one you mean")
}

func (c *Commands) count(table, podcastID string) (int, error) {
	var count int64
	err := c.DB.Table(table).Where("podcast_id = ?", podcastID).Count(&count).Error
	return int(count), err
}

func plural(count int, noun string) string {
	if count == 1 {
		return "1 " + noun
	}
	return fmt.Sprintf("%d %ss", count, noun)
}
