package controllers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"podfish/api/middleware"
	"podfish/api/models"
	"podfish/api/security"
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
	finish(c, "change password", err)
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

type userSettings struct {
	IsTrusted *bool `json:"is_trusted" binding:"required"`
}

// @Tags admin
// @Router /users/{id} [put]
// @Param id path string true "User ID"
// @Param request body controllers.userSettings true "Request body"
// @Success 204
func (ctl *Controller) PutUser(c *gin.Context) {
	var req userSettings
	if !bind(c, &req) {
		return
	}
	result := ctl.db.Model(&models.User{}).Where("user_id = ?", c.Param("id")).Update("is_trusted", *req.IsTrusted)
	finishChange(c, "update user", "User not found", result)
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
	finishChange(c, "remove user", "User not found", result)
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
	url, err := security.CreateLink(ctl.db, ctl.cfg.PublicURL, models.LinkReset, &user.UserID)
	if err != nil {
		middleware.AbortInternal(c, "create reset link", err)
		return
	}
	c.JSON(http.StatusCreated, linkResponse{URL: url})
}
