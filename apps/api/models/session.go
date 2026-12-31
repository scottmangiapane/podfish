package models

import "time"

type Session struct {
	SessionID       string    `json:"session_id" gorm:"primaryKey"`
	UserID          string    `json:"-"`
	User            User      `json:"-"`
	TokenHash       string    `json:"-"`
	DeviceName      string    `json:"device_name"`
	LifetimeSeconds int64     `json:"-"`
	CreatedAt       time.Time `json:"created_at"`
	LastUsedAt      time.Time `json:"last_used_at"`
	IsCurrent       bool      `json:"is_current" gorm:"-"` // the one that made the request
	ExpiresAt       time.Time `json:"-"`
}
