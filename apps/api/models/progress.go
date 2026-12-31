package models

import "time"

type Progress struct {
	UserID    string `json:"-" gorm:"primaryKey"`
	EpisodeID string `json:"episode_id" gorm:"primaryKey"`
	Position  int    `json:"position"` // in seconds
	Played    bool   `json:"played"`
	// How long the audio was in seconds, or 0 if unknown. Ads can make it different for everyone.
	Duration  int       `json:"duration"`
	UpdatedAt time.Time `json:"-"` // when the user listened, which may be long before it synced
	// Unlike UpdatedAt, this doesn't change when an episode is marked as played.
	ListenedAt *time.Time `json:"-"`
	Version    int64      `json:"-"` // the user's sync that last changed this
}

func (Progress) TableName() string { return "progress" }
