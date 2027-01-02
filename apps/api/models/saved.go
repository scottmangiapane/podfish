package models

import "time"

const (
	SaveOff = "off"
	SaveNew = "new" // episodes found after this was chosen
	SaveAll = "all"
)

// SavedEpisode is an episode's audio on the server, or a request to download it.
type SavedEpisode struct {
	EpisodeID     string     `gorm:"primaryKey"`
	IsManual      bool       // chosen by someone, instead of by the podcast's setting
	NextAttemptAt *time.Time // set while there's something to download
	Attempts      int
	Error         string // from the latest attempt
	Path          string // inside of the podcasts folder, or empty if there's no file
	ContentType   string
	Size          int64
	SavedAt       *time.Time
	ImagePath     string // the original image, which can be shared with other episodes or the podcast
	ImageTriedAt  *time.Time
}
