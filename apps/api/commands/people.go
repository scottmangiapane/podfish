package commands

import (
	"gorm.io/gorm/clause"

	"podfish/api/database"
	"podfish/api/models"
	"podfish/api/security"
)

func (c *Commands) resetPassword(username string) error {
	user, err := c.findUser(username)
	if err != nil {
		return err
	}
	url, err := security.CreateLink(c.DB, c.Config.PublicURL, models.LinkReset, &user.UserID)
	if err != nil {
		return err
	}
	c.print("This link works once and expires in 24 hours:\n%s", url)
	return nil
}

// subscribe is the only way to get a podcast that doesn't have an address.
func (c *Commands) subscribe(username, name string) error {
	user, err := c.findUser(username)
	if err != nil {
		return err
	}
	podcast, err := c.findPodcast(name)
	if err != nil {
		return err
	}
	result := c.DB.Clauses(clause.OnConflict{DoNothing: true}).Create(&models.Subscription{
		UserID: user.UserID, PodcastID: podcast.PodcastID, CreatedAt: database.Now(),
	})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		c.print("%s is already subscribed to %q.", user.Username, podcast.Title)
		return nil
	}
	c.print("Subscribed %s to %q.", user.Username, podcast.Title)
	if podcast.RSS != "" {
		c.print("They can see the address of its feed, which may be private.")
	}
	return nil
}
