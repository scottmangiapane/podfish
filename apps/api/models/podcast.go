// Package models has the tables of the database.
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
