package models

import "time"

type Podcast struct {
	PodcastID     string     `json:"podcast_id" gorm:"primaryKey"`
	RSS           string     `json:"rss" gorm:"column:rss"`
	Title         string     `json:"title"`
	Author        string     `json:"author"`
	Description   string     `json:"description"`
	ImageURL      string     `json:"image_url"`
	ETag          string     `json:"-" gorm:"column:etag"`
	LastModified  string     `json:"-"`
	LastSyncAt    *time.Time `json:"last_sync_at"`
	LastSyncError string     `json:"last_sync_error"`
	FailureCount  int        `json:"-"`
	NextSyncAt    time.Time  `json:"-"`
	SaveMode      string     `json:"save_mode"`
	SaveModeSince *time.Time `json:"-"`
	MovedTo       string     `json:"-"` // where the feed redirects to, until RSS is changed to it
	MovedSince    *time.Time `json:"-"`
	CreatedAt     time.Time  `json:"-"`
}

type Subscription struct {
	UserID    string `gorm:"primaryKey"`
	PodcastID string `gorm:"primaryKey"`
	HideNew   bool   // from the list of new episodes
	CreatedAt time.Time
}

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
