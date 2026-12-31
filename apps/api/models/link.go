package models

import "time"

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
