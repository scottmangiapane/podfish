package models

import "time"

type Subscription struct {
	UserID    string `gorm:"primaryKey"`
	PodcastID string `gorm:"primaryKey"`
	HideNew   bool   // from the list of new episodes
	CreatedAt time.Time
}
