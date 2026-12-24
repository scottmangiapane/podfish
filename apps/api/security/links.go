package security

import (
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"

	"podcastapp/api/database"
	"podcastapp/api/models"
)

var ErrInvalidLink = errors.New("link is invalid or has expired")

var linkPages = map[string]string{
	models.LinkInvite: "sign-up",
	models.LinkReset:  "reset-password",
	models.LinkSetup:  "sign-up",
}

func CreateLink(db *gorm.DB, publicURL, kind string, userID *string, lifetime time.Duration) (string, error) {
	token := NewToken()
	now := database.Now()
	link := models.Link{
		TokenHash: HashToken(token),
		Kind:      kind,
		UserID:    userID,
		CreatedAt: now,
		ExpiresAt: now.Add(lifetime),
	}
	if err := db.Create(&link).Error; err != nil {
		return "", err
	}
	// Browsers don't send the part after "#", which keeps the token out of logs.
	return fmt.Sprintf("%s/%s#token=%s", publicURL, linkPages[kind], token), nil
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
