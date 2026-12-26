package models

import "time"

type User struct {
	UserID       string    `json:"user_id" gorm:"primaryKey"`
	Username     string    `json:"username"`
	PasswordHash string    `json:"-"`
	IsAdmin      bool      `json:"is_admin"`
	IsTrusted    bool      `json:"is_trusted"` // may save podcasts on the server, like admins can
	CreatedAt    time.Time `json:"created_at"`
}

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

// CanSave reports whether they may choose what's saved on the server.
func (u User) CanSave() bool { return u.IsAdmin || u.IsTrusted }

const (
	LinkInvite = "invite"
	LinkReset  = "reset"
	LinkSetup  = "setup"
)

// Link is a one-time token that gets sent to someone. Its row is deleted on use.
type Link struct {
	TokenHash string `gorm:"primaryKey"`
	Kind      string
	UserID    *string // set for password resets only
	CreatedAt time.Time
	ExpiresAt time.Time
}
