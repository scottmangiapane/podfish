package feeds

import (
	"net/http"
	"net/url"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"podfish/api/database"
	"podfish/api/models"
)

// Some hosts call a redirect permanent even though it's to a temporary link. Those
// change all the time, so a feed has to stay at its new address for a while first.
const moveDelay = 7 * 24 * time.Hour

type oldFeed struct {
	RSS       string `gorm:"column:rss;primaryKey"`
	PodcastID string
}

// watchMoves returns a client that follows redirects like the original, and a
// function for the address that the feed has permanently moved to, if any.
func watchMoves(client *http.Client) (*http.Client, func() string) {
	movedTo, isPermanent := "", true
	watched := *client
	watched.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if len(via) >= 10 {
			return errUnreachable
		}
		from := via[len(via)-1].URL
		status := req.Response.StatusCode
		isPermanent = isPermanent && isSafeMove(from, req.URL) &&
			(status == http.StatusMovedPermanently || status == http.StatusPermanentRedirect)
		if isPermanent {
			movedTo = req.URL.String()
		}
		return nil
	}
	return &watched, func() string {
		if moved, err := normalizeURL(movedTo); err == nil {
			return moved
		}
		return ""
	}
}

// isSafeMove is false if the new address would lose encryption or a password.
func isSafeMove(from, to *url.URL) bool {
	return from.User == nil && (from.Scheme != "https" || to.Scheme == "https")
}

// followMove switches to a feed's new address once it's clear that it's staying
// there. Otherwise, the podcast would break when the old host stops redirecting.
func followMove(tx *gorm.DB, podcast *models.Podcast, movedTo string) error {
	now := database.Now()
	if movedTo == podcast.RSS {
		movedTo = ""
	}
	if movedTo != podcast.MovedTo {
		podcast.MovedTo = movedTo
		podcast.MovedSince = &now
		return nil
	}
	if movedTo == "" || podcast.MovedSince == nil || now.Sub(*podcast.MovedSince) < moveDelay {
		return nil
	}
	var count int64
	if err := tx.Model(&models.Podcast{}).Where("rss = ?", movedTo).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 { // It was also added from there. Both keep working while the old host redirects.
		return nil
	}
	if err := saveOldFeed(tx, podcast.RSS, podcast.PodcastID); err != nil {
		return err
	}
	podcast.RSS = movedTo
	podcast.MovedTo = ""
	podcast.MovedSince = nil
	return nil
}

func saveOldFeed(tx *gorm.DB, rss, podcastID string) error {
	return tx.Clauses(clause.OnConflict{UpdateAll: true}).Create(&oldFeed{RSS: rss, PodcastID: podcastID}).Error
}

// find returns the podcast with an address that it has now or had before.
func (s *Service) find(rss string) (*models.Podcast, error) {
	var podcast models.Podcast
	err := s.db.
		Where("rss = ? OR podcast_id IN (SELECT podcast_id FROM old_feeds WHERE rss = ?)", rss, rss).
		Order(clause.Expr{SQL: "rss = ? DESC", Vars: []any{rss}}).
		Take(&podcast).Error
	return &podcast, err
}
