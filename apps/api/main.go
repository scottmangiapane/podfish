package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"podfish/api/config"
	"podfish/api/controllers"
	"podfish/api/covers"
	"podfish/api/database"
	"podfish/api/directory"
	"podfish/api/feeds"
	"podfish/api/httpclient"
	"podfish/api/library"
	"podfish/api/models"
	"podfish/api/security"
	"podfish/api/worker"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	db, err := database.Open(cfg.DatabasePath)
	if err != nil {
		log.Fatal(err)
	}

	switch args := os.Args[1:]; {
	case len(args) == 0:
		err = serve(cfg, db)
	case len(args) == 2 && args[0] == "reset-password":
		err = printResetLink(cfg, db, args[1])
	default:
		err = errors.New("usage: api [reset-password <username>]")
	}
	err = errors.Join(err, database.Close(db))
	if err != nil {
		log.Fatal(err)
	}
}

func serve(cfg config.Config, db *gorm.DB) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := printSetupLink(cfg, db); err != nil {
		return err
	}
	client := httpclient.New(cfg.PrivateFeeds...)
	service := feeds.NewService(db, cfg.FeedPollInterval, client)
	store, err := covers.NewStore(db, filepath.Join(filepath.Dir(cfg.DatabasePath), "covers"), client)
	if err != nil {
		return err
	}
	lib := library.New(db, cfg.PodcastsDir, client)
	dir := directory.New(client, cfg.PodcastIndexURL, cfg.PodcastIndexKey, cfg.PodcastIndexSecret)
	gin.SetMode(gin.ReleaseMode)
	router, err := controllers.NewRouter(cfg, db, dir, service, store, lib)
	if err != nil {
		return err
	}
	server := &http.Server{
		Addr:              cfg.Address,
		Handler:           router,
		IdleTimeout:       2 * time.Minute,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       time.Minute,
	}
	var wg sync.WaitGroup
	defer wg.Wait()
	wg.Go(func() { worker.Run(ctx, db, service, store) })
	wg.Go(func() { lib.Run(ctx) })
	if dir != nil {
		wg.Go(func() { worker.PrepareDiscover(ctx, dir, store) })
	}
	wg.Go(func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		server.Shutdown(shutdownCtx)
	})
	log.Printf("Listening on %v", cfg.Address)
	if err := server.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		stop()
		return err
	}
	return nil
}

// The first account becomes the admin, so it takes a link from the logs to make
// sure a stranger can't get there first.
func printSetupLink(cfg config.Config, db *gorm.DB) error {
	var count int64
	if err := db.Model(&models.User{}).Count(&count).Error; err != nil || count > 0 {
		return err
	}
	url, err := security.CreateLink(db, cfg.PublicURL, models.LinkSetup, nil)
	if err != nil {
		return err
	}
	log.Printf("No accounts yet. Create the admin account within 24 hours at: %v", url)
	return nil
}

func printResetLink(cfg config.Config, db *gorm.DB, username string) error {
	var user models.User
	err := db.First(&user, "username = ?", strings.ToLower(username)).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return fmt.Errorf("no user named %q", username)
	}
	if err != nil {
		return err
	}
	url, err := security.CreateLink(db, cfg.PublicURL, models.LinkReset, &user.UserID)
	if err != nil {
		return err
	}
	fmt.Printf("This link works once and expires in 24 hours:\n%s\n", url)
	return nil
}
