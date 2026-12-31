// Package middleware has the checks that requests go through before they're handled.
package middleware

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"podfish/api/database"
	"podfish/api/models"
	"podfish/api/security"
)

const (
	// Browsers share cookies between ports, so a plain name could clash with other apps on the same server.
	SessionCookie = "podfish_session"

	renewInterval = time.Hour
	sessionKey    = "session"
)

// RequireAuth accepts a cookie (web app) or a bearer token (native apps).
func RequireAuth(db *gorm.DB, secureCookies bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		token, isBearer := strings.CutPrefix(c.GetHeader("Authorization"), "Bearer ")
		if !isBearer {
			token, _ = c.Cookie(SessionCookie)
		}
		if token == "" {
			Abort(c, http.StatusUnauthorized, "Unauthorized")
			return
		}

		now := database.Now()
		var session models.Session
		err := db.Preload("User").First(&session, "token_hash = ? AND expires_at > ?", security.HashToken(token), now).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			Abort(c, http.StatusUnauthorized, "Unauthorized")
			return
		}
		if err != nil {
			AbortInternal(c, "check session", err)
			return
		}

		// Sessions stay alive for as long as they're being used.
		if now.Sub(session.LastUsedAt) > renewInterval {
			lifetime := time.Duration(session.LifetimeSeconds) * time.Second
			err := db.Model(&session).Updates(map[string]any{"last_used_at": now, "expires_at": now.Add(lifetime)}).Error
			if err != nil {
				AbortInternal(c, "renew session", err)
				return
			}
			if !isBearer {
				SetSessionCookie(c, token, lifetime, secureCookies)
			}
		}
		c.Set(sessionKey, &session)
	}
}

func RequireAdmin(c *gin.Context) {
	if !GetSession(c).User.IsAdmin {
		Abort(c, http.StatusForbidden, "Only admins can do that")
	}
}

func RequireSaver(c *gin.Context) {
	if !GetSession(c).User.CanSave() {
		Abort(c, http.StatusForbidden, "Only admins and trusted people can do that")
	}
}

func GetSession(c *gin.Context) *models.Session {
	return c.MustGet(sessionKey).(*models.Session)
}

func GetUserID(c *gin.Context) string { return GetSession(c).UserID }

func SetSessionCookie(c *gin.Context, token string, lifetime time.Duration, secure bool) {
	http.SetCookie(c.Writer, &http.Cookie{
		HttpOnly: true,
		MaxAge:   int(lifetime.Seconds()),
		Name:     SessionCookie,
		Path:     "/",
		SameSite: http.SameSiteLaxMode,
		Secure:   secure,
		Value:    token,
	})
}
