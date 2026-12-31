package controllers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"podfish/api/database"
	"podfish/api/middleware"
	"podfish/api/models"
	"podfish/api/security"
)

const (
	longSession  = 90 * 24 * time.Hour
	shortSession = 12 * time.Hour
)

type sessionRequest struct {
	DeviceName string `json:"device_name" binding:"max=100"`
	RememberMe bool   `json:"remember_me"`
	// Native apps set this to get a token back instead of a cookie.
	UseToken bool `json:"use_token"`
}

type sessionResponse struct {
	Token string      `json:"token,omitempty"`
	User  models.User `json:"user"`
}

func (ctl *Controller) startSession(c *gin.Context, code int, user models.User, req sessionRequest) {
	lifetime := shortSession
	if req.RememberMe || req.UseToken {
		lifetime = longSession
	}
	token := security.NewToken()
	now := database.Now()
	session := models.Session{
		SessionID:       uuid.NewString(),
		UserID:          user.UserID,
		TokenHash:       security.HashToken(token),
		DeviceName:      req.DeviceName,
		LifetimeSeconds: int64(lifetime.Seconds()),
		CreatedAt:       now,
		LastUsedAt:      now,
		ExpiresAt:       now.Add(lifetime),
	}
	if err := ctl.db.Omit("User").Create(&session).Error; err != nil {
		middleware.AbortInternal(c, "start session", err)
		return
	}

	res := sessionResponse{User: user}
	if req.UseToken {
		res.Token = token
	} else {
		middleware.SetSessionCookie(c, token, lifetime, ctl.cfg.UsesTLS())
	}
	c.JSON(code, res)
}

// @Tags sessions
// @Router /sessions [get]
// @Success 200 {object} []models.Session
func (ctl *Controller) GetSessions(c *gin.Context) {
	sessions := []models.Session{}
	err := ctl.db.Order("last_used_at DESC").Find(&sessions, "user_id = ?", middleware.GetUserID(c)).Error
	if err != nil {
		middleware.AbortInternal(c, "get sessions", err)
		return
	}
	for i := range sessions {
		sessions[i].IsCurrent = sessions[i].SessionID == middleware.GetSession(c).SessionID
	}
	c.JSON(http.StatusOK, sessions)
}

// @Tags sessions
// @Router /sessions/{id} [delete]
// @Param id path string true "Session ID"
// @Success 204
func (ctl *Controller) DeleteSession(c *gin.Context) {
	result := ctl.db.Delete(&models.Session{}, "session_id = ? AND user_id = ?", c.Param("id"), middleware.GetUserID(c))
	finishChange(c, "sign out device", "Session not found", result)
}
