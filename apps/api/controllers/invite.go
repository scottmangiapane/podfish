package controllers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"podfish/api/database"
	"podfish/api/middleware"
	"podfish/api/models"
	"podfish/api/security"
)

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
	finishChange(c, "cancel invite", "That invite was already used or canceled", result)
}

// @Tags admin
// @Router /invites [post]
// @Success 201 {object} controllers.linkResponse
func (ctl *Controller) PostInvite(c *gin.Context) {
	url, err := security.CreateLink(ctl.db, ctl.cfg.PublicURL, models.LinkInvite, nil)
	if err != nil {
		middleware.AbortInternal(c, "create invite", err)
		return
	}
	c.JSON(http.StatusCreated, linkResponse{URL: url})
}
