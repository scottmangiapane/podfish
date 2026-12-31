package security

import (
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"

	"podfish/api/database"
	"podfish/api/models"
)

var ErrInvalidLink = errors.New("link is invalid or has expired")

// The app also says how long invites and password resets last.
var linkKinds = map[string]struct {
	lifetime time.Duration
	page     string
}{
	models.LinkInvite: {7 * 24 * time.Hour, "sign-up"},
	models.LinkReset:  {24 * time.Hour, "reset-password"},
	models.LinkSetup:  {24 * time.Hour, "sign-up"},
}

// CreateLink returns the URL to send to someone. Only password resets have a user.
func CreateLink(db *gorm.DB, publicURL, kind string, userID *string) (string, error) {
	token := NewToken()
	now := database.Now()
	link := models.Link{
		TokenHash: HashToken(token),
		Kind:      kind,
		UserID:    userID,
		CreatedAt: now,
		ExpiresAt: now.Add(linkKinds[kind].lifetime),
	}
	if err := db.Create(&link).Error; err != nil {
		return "", err
	}
	// Browsers don't send the part after "#", which keeps the token out of logs.
	return fmt.Sprintf("%s/%s#token=%s", publicURL, linkKinds[kind].page, token), nil
}

// UseLink must run in the same transaction as whatever the link allows.
func UseLink(tx *gorm.DB, token string, kinds ...string) (*models.Link, error) {
	var link models.Link
	err := tx.First(&link, "token_hash = ? AND kind IN ? AND expires_at > ?", HashToken(token), kinds, database.Now()).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrInvalidLink
	}
	if err != nil {
		return nil, err
	}
	result := tx.Delete(&models.Link{}, "token_hash = ?", link.TokenHash)
	if result.Error != nil {
		return nil, result.Error
	}
	if result.RowsAffected != 1 { // Someone else used it first.
		return nil, ErrInvalidLink
	}
	return &link, nil
}
