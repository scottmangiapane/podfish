package models

import "time"

type Progress struct {
	UserID    string    `json:"-" gorm:"primaryKey"`
	EpisodeID string    `json:"episode_id" gorm:"primaryKey"`
	Position  int       `json:"position"` // in seconds
	Played    bool      `json:"played"`
	UpdatedAt time.Time `json:"-"` // when the user listened, which may be long before it synced
	Version   int64     `json:"-"` // the user's sync that last changed this
}

func (Progress) TableName() string { return "progress" }
