package library

import (
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"

	"podfish/api/models"
)

const (
	marker        = ".podfish"
	partialSuffix = ".part"
)

// Problem is something an admin has to fix before anything else can be saved.
type Problem struct{ message string }

func (p *Problem) Error() string { return p.message }

var (
	errFull       = &Problem{"The disk is almost full, so nothing else is being saved."}
	errMissing    = &Problem{"The folder for saved episodes is empty, but it shouldn't be. Is its drive connected?"}
	errUnwritable = &Problem{"The server can't write to the folder for saved episodes. With Docker, it has to belong to user 1000."}
)

// Check returns what's stopping episodes from being saved, if anything.
func (l *Library) Check() *Problem {
	if err := os.MkdirAll(l.dir, 0o755); err != nil {
		return errUnwritable
	}
	root, err := os.OpenRoot(l.dir)
	if err != nil {
		return errUnwritable
	}
	defer root.Close()

	// If a drive isn't connected, its folder is often still there, but empty. Saving
	// to it would fill up another drive instead.
	if _, err := root.Stat(marker); errors.Is(err, os.ErrNotExist) && l.isEmpty() {
		var count int64
		if err := l.db.Model(&models.SavedEpisode{}).Where("path <> ''").Count(&count).Error; err != nil || count > 0 {
			return errMissing
		}
	}
	file, err := root.Create(marker)
	if err != nil {
		return errUnwritable
	}
	_, err = fmt.Fprintln(file, "Podfish uses this file to check that the drive is connected.")
	if errors.Join(err, file.Close()) != nil {
		return errUnwritable
	}
	if free, err := l.Free(); err == nil && free < l.minFree {
		return errFull
	}
	return nil
}

// isEmpty ignores hidden files. The marker is one too, so it's easily left behind
// when someone moves everything to another folder.
func (l *Library) isEmpty() bool {
	entries, err := os.ReadDir(l.dir)
	return err != nil || !slices.ContainsFunc(entries, func(entry os.DirEntry) bool {
		return !strings.HasPrefix(entry.Name(), ".")
	})
}
