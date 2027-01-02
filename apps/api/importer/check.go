package importer

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"podfish/api/archive"
	"podfish/api/covers"
	"podfish/api/feeds"
	"podfish/api/library"
)

func readFile(root *os.Root, name string) ([]byte, error) {
	file, err := root.Open(name)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, maxArchiveSize+1))
	if err == nil && len(data) > maxArchiveSize {
		err = errors.New(name + " is too large")
	}
	return data, err
}

func (p *Plan) checkPodcast(root *os.Root) {
	podcast := p.archive.Podcast
	if p.Title = feeds.PlainText(podcast.Title); p.Title == "" {
		p.problem("the podcast has no title")
	}
	if podcast.RSS != nil {
		rss, err := feeds.NormalizeURL(*podcast.RSS)
		if err != nil {
			p.problem("rss isn't an address that starts with http:// or https://. If it's unknown, set it to null")
		}
		p.rss = rss
	}
	p.check = podcast.RSS != nil
	if podcast.CheckFeed != nil {
		if p.check = *podcast.CheckFeed; p.check && podcast.RSS == nil {
			p.problem("check_feed is true, but rss is null")
		}
	}
	p.checkImage(root, "the cover", podcast.Cover)
}

func (p *Plan) checkEpisodes(root *os.Root) {
	files, guids := map[string]int{}, map[string]int{}
	for index, entry := range p.archive.Episodes {
		name := fmt.Sprintf("episode %d (%q)", index+1, entry.Title)
		episode := Episode{Episode: entry}
		if episode.Title = feeds.PlainText(entry.Title); episode.Title == "" {
			p.problem("%s has no title", name)
		}
		if entry.Duration < 0 {
			p.problem("%s has a negative duration", name)
		}
		if entry.Published == nil {
			episode.publishedAt = time.Unix(int64(index)+1, 0).UTC() // Keeps their order.
		} else if date, err := archive.ParseDate(*entry.Published); err != nil {
			p.problem("%s: %v", name, err)
		} else if date.Year() <= 1970 || date.After(time.Now().AddDate(0, 0, 2)) {
			p.problem("%s can't be from %s. If the date is unknown, set it to null", name, *entry.Published)
		} else {
			episode.publishedAt = date
		}
		if other, ok := files[filepath.Clean(entry.File)]; ok {
			p.problem("%s has the same file as episode %d", name, other)
		}
		files[filepath.Clean(entry.File)] = index + 1
		if other, ok := guids[entry.GUID]; ok && entry.GUID != "" {
			p.problem("%s has the same guid as episode %d", name, other)
		}
		guids[entry.GUID] = index + 1
		if err := checkFile(root, entry.File, func(file *os.File) error {
			_, _, err := library.CheckAudio(file)
			return err
		}); err != nil {
			p.problem("%s: %s %v", name, quoted(entry.File), err)
		}
		p.checkImage(root, name, entry.Image)
		p.Episodes = append(p.Episodes, episode)
	}
}

func (p *Plan) checkImage(root *os.Root, name, path string) {
	if path == "" {
		return
	}
	err := checkFile(root, path, func(file *os.File) error { return covers.CheckImage(file) })
	if err != nil {
		p.problem("%s: %s can't be used as an image: %v", name, quoted(path), err)
	}
}

func quoted(path string) string {
	if path == "" {
		return "its file"
	}
	return fmt.Sprintf("%q", path)
}

// checkFile never follows a path out of the folder.
func checkFile(root *os.Root, path string, check func(*os.File) error) error {
	if path == "" {
		return errors.New("is missing")
	}
	info, err := root.Stat(path)
	if errors.Is(err, os.ErrNotExist) {
		return errors.New("doesn't exist")
	}
	if err != nil {
		return errors.New("can't be read, or isn't inside of the folder")
	}
	if !info.Mode().IsRegular() {
		return errors.New("isn't a file")
	}
	file, err := root.Open(path)
	if err != nil {
		return errors.New("can't be read")
	}
	defer file.Close()
	return check(file)
}
