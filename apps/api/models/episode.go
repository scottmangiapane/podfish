package models

import "time"

// UnknownGUID starts the IDs of imported episodes that came without one.
const UnknownGUID = "podfish:"

type Episode struct {
	EpisodeID   string    `json:"episode_id" gorm:"primaryKey"`
	PodcastID   string    `json:"podcast_id"`
	GUID        string    `json:"guid" gorm:"column:guid"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	PublishedAt time.Time `json:"published_at"` // in 1970 if unknown
	Duration    int       `json:"duration"`
	AudioURL    string    `json:"audio_url"`
	ImageURL    string    `json:"image_url"`
	InFeed      bool      `json:"-"` // Publishers can remove episodes, but we keep them.
	CreatedAt   time.Time `json:"-"`
}
