package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"sync"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"podfish/api/commands"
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

	err = run(cfg, db, os.Args[1:])
	err = errors.Join(err, database.Close(db))
	if err != nil {
		log.Fatal(err)
	}
}

func run(cfg config.Config, db *gorm.DB, args []string) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	client := httpclient.New(cfg.PrivateFeeds...)
	service := feeds.NewService(db, cfg.FeedPollInterval, client)
	store, err := covers.NewStore(db, filepath.Join(filepath.Dir(cfg.DatabasePath), "covers"), client)
	if err != nil {
		return err
	}
	lib := library.New(db, cfg.PodcastsDir, client, store)
	if len(args) > 0 {
		command := commands.Commands{
			Config: cfg, Covers: store, DB: db, Feeds: service, In: os.Stdin, Library: lib, Out: os.Stdout,
		}
		return command.Run(ctx, args)
	}

	if err := printSetupLink(cfg, db); err != nil {
		return err
	}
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
