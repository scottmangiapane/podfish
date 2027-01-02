// Package controllers has the handler of each endpoint.
package controllers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"podfish/api/config"
	"podfish/api/covers"
	"podfish/api/directory"
	"podfish/api/docs"
	"podfish/api/feeds"
	"podfish/api/library"
	"podfish/api/middleware"
)

const (
	maxBodySize = 64 * 1024
	maxOPMLSize = 5 * 1024 * 1024
)

type Controller struct {
	cfg       config.Config
	covers    *covers.Store
	db        *gorm.DB
	directory *directory.Directory // nil if it isn't set up
	feeds     *feeds.Service
	library   *library.Library
}

// @title       Podfish API
// @version     1
// @description Sign in to the web app first, and requests from this page will use your account. They change your real data.
// @BasePath    /api/v1
func NewRouter(cfg config.Config, db *gorm.DB, dir *directory.Directory, service *feeds.Service, store *covers.Store, lib *library.Library) (*gin.Engine, error) {
	ctl := &Controller{cfg: cfg, covers: store, db: db, directory: dir, feeds: service, library: lib}

	r := gin.New()
	if err := r.SetTrustedProxies(cfg.TrustedProxies); err != nil {
		return nil, err
	}
	protectOrigin, err := middleware.ProtectOrigin(cfg.WebOrigin)
	if err != nil {
		return nil, err
	}
	r.Use(gin.Logger(), gin.Recovery(), securityHeaders(cfg.UsesTLS()), protectOrigin)
	r.NoRoute(serveWeb(cfg.WebDir))
	r.GET("/healthz", func(c *gin.Context) { c.String(http.StatusOK, "OK") })

	if cfg.APIDocs {
		r.GET("/api/docs/*file", docs.Handler)
	}

	v1 := r.Group("/api/v1", middleware.LimitBody(maxBodySize))
	requireAuth := middleware.RequireAuth(db, cfg.UsesTLS())

	// Auth
	limited := v1.Group("/auth", middleware.RateLimit(20, 5*time.Minute))
	limited.POST("/reset-password", ctl.PostResetPassword)
	limited.POST("/sign-in", ctl.PostSignIn)
	limited.POST("/sign-up", ctl.PostSignUp)

	v1.GET("/auth/setup", ctl.GetSetup)

	authorized := v1.Group("/", requireAuth)
	authorized.POST("/auth/sign-out", ctl.PostSignOut)

	// Discover
	authorized.GET("/discover", ctl.GetDiscover)
	discover := authorized.Group("/discover", ctl.requireDirectory)
	discover.GET("/covers/:token", ctl.GetDiscoverCover)
	discoverLimit := middleware.RateLimitUser(100, 5*time.Minute)
	discover.GET("/podcasts/:id", discoverLimit, ctl.GetDiscoverPodcast)
	discover.GET("/popular", discoverLimit, ctl.GetDiscoverPopular)
	discover.GET("/search", discoverLimit, ctl.GetDiscoverSearch)

	// Episodes
	authorized.GET("/episodes", ctl.GetEpisodes)
	authorized.GET("/episodes/:id", ctl.GetEpisode)
	authorized.GET("/episodes/:id/audio", ctl.GetEpisodeAudio)
	authorized.GET("/episodes/:id/cover", ctl.GetEpisodeCover)
	authorized.GET("/episodes/:id/cover/color", ctl.GetEpisodeCoverColor)
	authorized.GET("/episodes/:id/next", ctl.GetNextEpisodes)
	authorized.GET("/episodes/history", ctl.GetHistory)
	authorized.GET("/episodes/in-progress", ctl.GetInProgressEpisodes)
	authorized.GET("/episodes/new", ctl.GetNewEpisodes)

	// Progress
	authorized.POST("/progress/sync", ctl.PostProgressSync)

	// Queue
	authorized.POST("/queue/sync", ctl.PostQueueSync)

	// Saving
	savers := authorized.Group("/saving", middleware.RequireSaver)
	savers.POST("/episodes/:id", ctl.PostSavedEpisode)
	savers.PUT("/podcasts/:id", ctl.PutSavedPodcast)

	// Sessions
	authorized.GET("/sessions", ctl.GetSessions)
	authorized.DELETE("/sessions/:id", ctl.DeleteSession)

	// Subscriptions
	authorized.GET("/subscriptions", ctl.GetSubscriptions)
	authorized.POST("/subscriptions", ctl.PostSubscription)
	authorized.GET("/subscriptions/:id", ctl.GetSubscription)
	authorized.GET("/subscriptions/:id/cover", ctl.GetSubscriptionCover)
	authorized.POST("/subscriptions/:id", ctl.PostResubscription)
	authorized.PUT("/subscriptions/:id", ctl.PutSubscription)
	authorized.DELETE("/subscriptions/:id", ctl.DeleteSubscription)
	// Outside of the group, since these are larger than its limit.
	r.POST("/api/v1/subscriptions/import", middleware.LimitBody(maxOPMLSize), requireAuth, ctl.PostSubscriptionsImport)

	// Users
	authorized.GET("/users/me", ctl.GetMe)
	passwordLimit := middleware.RateLimit(20, 5*time.Minute)
	authorized.PUT("/users/me/password", passwordLimit, ctl.PutMyPassword)

	// Admin
	admin := authorized.Group("/", middleware.RequireAdmin)
	admin.PUT("/podcasts/:id", ctl.PutPodcast)
	admin.GET("/invites", ctl.GetInvites)
	admin.POST("/invites", ctl.PostInvite)
	admin.DELETE("/invites/:id", ctl.DeleteInvite)
	admin.GET("/saving", ctl.GetSaving)
	admin.DELETE("/saving/episodes/:id", ctl.DeleteSavedEpisode)
	admin.DELETE("/saving/podcasts/:id", ctl.DeleteSavedPodcast)
	admin.POST("/saving/podcasts/:id/retry", ctl.PostSavedPodcastRetry)
	admin.GET("/users", ctl.GetUsers)
	admin.PUT("/users/:id", ctl.PutUser)
	admin.DELETE("/users/:id", ctl.DeleteUser)
	admin.POST("/users/:id/reset-link", ctl.PostUserResetLink)

	return r, nil
}

func securityHeaders(usesTLS bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		c.Header("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'")
		c.Header("Referrer-Policy", "no-referrer")
		c.Header("X-Content-Type-Options", "nosniff")
		if usesTLS {
			c.Header("Strict-Transport-Security", "max-age=31536000")
		}
	}
}
