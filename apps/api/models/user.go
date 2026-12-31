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

// CanSave reports whether they may choose what's saved on the server.
func (u User) CanSave() bool { return u.IsAdmin || u.IsTrusted }
