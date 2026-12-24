package controllers

import (
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"podcastapp/api/database"
	"podcastapp/api/middleware"
	"podcastapp/api/models"
	"podcastapp/api/security"
)

const (
	AdminResetLifetime = 24 * time.Hour
	inviteLifetime     = 7 * 24 * time.Hour
)

type linkResponse struct {
	URL string `json:"url"`
}

// @Tags users
// @Router /users/me [get]
// @Success 200 {object} models.User
func (ctl *Controller) GetMe(c *gin.Context) {
	c.JSON(http.StatusOK, middleware.GetSession(c).User)
}

type emailRequest struct {
	CurrentPassword string `json:"current_password" binding:"required,max=128"`
	Email           string `json:"email"` // empty to remove
}

// @Tags users
// @Router /users/me/email [put]
// @Param request body controllers.emailRequest true "Request body"
// @Success 200 {object} models.User
func (ctl *Controller) PutMyEmail(c *gin.Context) {
	var req emailRequest
	if !bind(c, &req) {
		return
	}
	email, ok := parseEmail(req.Email)
	if !ok {
		middleware.Abort(c, http.StatusUnprocessableEntity, "Email is invalid")
		return
	}
	user := middleware.GetSession(c).User
	// Whoever controls the email can reset the password.
	if !security.CheckPassword(user.PasswordHash, req.CurrentPassword) {
		middleware.Abort(c, http.StatusForbidden, "Current password is incorrect")
		return
	}

	err := ctl.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&user).Update("email", email).Error; err != nil {
			return err
		}
		// Reset links may have been sent to the old email.
		return tx.Delete(&models.Link{}, "user_id = ?", user.UserID).Error
	})
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		middleware.Abort(c, http.StatusConflict, "That email is already in use")
		return
	}
	if err != nil {
		middleware.AbortInternal(c, "change email", err)
		return
	}
	user.Email = email
	c.JSON(http.StatusOK, user)
}

type passwordRequest struct {
	CurrentPassword string `json:"current_password" binding:"required,max=128"`
	NewPassword     string `json:"new_password" binding:"required,min=8,max=128"`
}

// @Tags users
// @Summary Change password and sign out other devices
// @Router /users/me/password [put]
// @Param request body controllers.passwordRequest true "Request body"
// @Success 204
func (ctl *Controller) PutMyPassword(c *gin.Context) {
	var req passwordRequest
	if !bind(c, &req) {
		return
	}
	session := middleware.GetSession(c)
	if !security.CheckPassword(session.User.PasswordHash, req.CurrentPassword) {
		middleware.Abort(c, http.StatusForbidden, "Current password is incorrect")
		return
	}
	hash := security.HashPassword(req.NewPassword)
	err := ctl.db.Transaction(func(tx *gorm.DB) error {
		return setPassword(tx, session.UserID, hash, session.SessionID)
	})
	if err != nil {
		middleware.AbortInternal(c, "change password", err)
		return
	}
	c.Status(http.StatusNoContent)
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
	c.JSON(http.StatusOK, sessions)
}

// @Tags sessions
// @Router /sessions/{id} [delete]
// @Param id path string true "Session ID"
// @Success 204
func (ctl *Controller) DeleteSession(c *gin.Context) {
	result := ctl.db.Delete(&models.Session{}, "session_id = ? AND user_id = ?", c.Param("id"), middleware.GetUserID(c))
	if result.Error != nil {
		middleware.AbortInternal(c, "sign out device", result.Error)
		return
	}
	if result.RowsAffected == 0 {
		middleware.Abort(c, http.StatusNotFound, "Session not found")
		return
	}
	c.Status(http.StatusNoContent)
}

type inviteResponse struct {
	InviteID  string    `json:"invite_id"`
	CreatedAt time.Time `json:"created_at"`
	ExpiresAt time.Time `json:"expires_at"`
}

// @Tags admin
// @Summary List invites that haven't been used yet
// @Router /invites [get]
// @Success 200 {object} []controllers.inviteResponse
func (ctl *Controller) GetInvites(c *gin.Context) {
	var links []models.Link
	err := ctl.db.Order("created_at DESC").
		Find(&links, "kind = ? AND expires_at > ?", models.LinkInvite, database.Now()).Error
	if err != nil {
		middleware.AbortInternal(c, "get invites", err)
		return
	}
	invites := []inviteResponse{}
	for _, link := range links {
		// The hash can't be turned back into a working link.
		invites = append(invites, inviteResponse{InviteID: link.TokenHash, CreatedAt: link.CreatedAt, ExpiresAt: link.ExpiresAt})
	}
	c.JSON(http.StatusOK, invites)
}

// @Tags admin
// @Router /invites/{id} [delete]
// @Param id path string true "Invite ID"
// @Success 204
func (ctl *Controller) DeleteInvite(c *gin.Context) {
	result := ctl.db.Delete(&models.Link{}, "token_hash = ? AND kind = ?", c.Param("id"), models.LinkInvite)
	if result.Error != nil {
		middleware.AbortInternal(c, "cancel invite", result.Error)
		return
	}
	if result.RowsAffected == 0 {
		middleware.Abort(c, http.StatusNotFound, "That invite was already used or canceled")
		return
	}
	c.Status(http.StatusNoContent)
}

// @Tags admin
// @Router /invites [post]
// @Success 201 {object} controllers.linkResponse
func (ctl *Controller) PostInvite(c *gin.Context) {
	url, err := security.CreateLink(ctl.db, ctl.cfg.PublicURL, models.LinkInvite, nil, inviteLifetime)
	if err != nil {
		middleware.AbortInternal(c, "create invite", err)
		return
	}
	c.JSON(http.StatusCreated, linkResponse{URL: url})
}

// @Tags admin
// @Router /users [get]
// @Success 200 {object} []models.User
func (ctl *Controller) GetUsers(c *gin.Context) {
	users := []models.User{}
	if err := ctl.db.Order("username").Find(&users).Error; err != nil {
		middleware.AbortInternal(c, "get users", err)
		return
	}
	c.JSON(http.StatusOK, users)
}

// @Tags admin
// @Summary Remove a user and everything they saved
// @Router /users/{id} [delete]
// @Param id path string true "User ID"
// @Success 204
func (ctl *Controller) DeleteUser(c *gin.Context) {
	// This also means there's always an admin left.
	if c.Param("id") == middleware.GetUserID(c) {
		middleware.Abort(c, http.StatusForbidden, "You can't remove yourself")
		return
	}
	result := ctl.db.Delete(&models.User{}, "user_id = ?", c.Param("id"))
	if result.Error != nil {
		middleware.AbortInternal(c, "remove user", result.Error)
		return
	}
	if result.RowsAffected == 0 {
		middleware.Abort(c, http.StatusNotFound, "User not found")
		return
	}
	c.Status(http.StatusNoContent)
}

// @Tags admin
// @Router /users/{id}/reset-link [post]
// @Param id path string true "User ID"
// @Success 201 {object} controllers.linkResponse
func (ctl *Controller) PostUserResetLink(c *gin.Context) {
	var user models.User
	err := ctl.db.First(&user, "user_id = ?", c.Param("id")).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		middleware.Abort(c, http.StatusNotFound, "User not found")
		return
	}
	if err != nil {
		middleware.AbortInternal(c, "get user", err)
		return
	}
	url, err := security.CreateLink(ctl.db, ctl.cfg.PublicURL, models.LinkReset, &user.UserID, AdminResetLifetime)
	if err != nil {
		middleware.AbortInternal(c, "create reset link", err)
		return
	}
	c.JSON(http.StatusCreated, linkResponse{URL: url})
}
