package importer

import (
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"time"

	"podfish/api/feeds"
	"podfish/api/models"
)

// match finds which episodes we already know. A wrong match is worse than none,
// because people would hear a different episode than they chose.
func (p *Plan) match(known []models.Episode) {
	byGUID := map[string]*models.Episode{}
	for i := range known {
		byGUID[known[i].GUID] = &known[i]
	}
	taken := map[string]int{}
	for i := range p.Episodes {
		if match := byGUID[p.Episodes[i].GUID]; match != nil && p.Episodes[i].GUID != "" {
			p.Episodes[i].Match = match
			taken[match.GUID] = i + 1
			if len(feeds.FindSimilar([]models.Episode{*match}, p.Episodes[i].Title, p.Episodes[i].publishedAt)) == 0 {
				p.note("episode %d (%q) has the guid of %q from %s. Is that the same one?",
					i+1, p.Episodes[i].Title, match.Title, match.PublishedAt.Format(time.DateOnly))
			}
		}
	}
	for i := range p.Episodes {
		episode := &p.Episodes[i]
		if episode.Match != nil {
			continue
		}
		name := fmt.Sprintf("episode %d (%q)", i+1, episode.Title)
		similar := feeds.FindSimilar(known, episode.Title, episode.publishedAt)
		if episode.GUID != "" { // Different IDs can still be the same episode, but only if there's nothing better for it.
			if len(similar) == 1 && taken[similar[0].GUID] == 0 {
				episode.Match = byGUID[similar[0].GUID]
				taken[similar[0].GUID] = i + 1
			}
			continue
		}
		switch {
		case len(similar) > 1:
			p.problem("%s could be any of %d episodes with the same title and date. Add its guid", name, len(similar))
		case len(similar) == 1 && taken[similar[0].GUID] > 0:
			p.problem("%s is the same episode as number %d. Remove one of them, or add their guids", name, taken[similar[0].GUID])
		case len(similar) == 1:
			episode.Match = byGUID[similar[0].GUID]
			taken[similar[0].GUID] = i + 1
		default:
			p.compareNew(i, name)
		}
	}
	for i, episode := range p.Episodes {
		if episode.Match == nil && episode.GUID == "" && episode.Published != nil {
			for _, other := range known {
				if taken[other.GUID] != 0 && other.PublishedAt.Format(time.DateOnly) == episode.publishedAt.Format(time.DateOnly) {
					p.note("episode %d (%q) is new, but it's from the same day as %q. Is that the same one?", i+1, episode.Title, other.Title)
					break
				}
			}
		}
	}
}

// compareNew looks for an earlier entry that seems to be the same new episode.
func (p *Plan) compareNew(index int, name string) {
	for other := range index {
		earlier := p.Episodes[other]
		if earlier.Match != nil || earlier.GUID != "" {
			continue
		}
		candidate := []models.Episode{{Title: earlier.Title, PublishedAt: earlier.publishedAt}}
		if len(feeds.FindSimilar(candidate, p.Episodes[index].Title, p.Episodes[index].publishedAt)) > 0 {
			p.problem("%s has the same title and date as number %d. Remove one of them, or add their guids", name, other+1)
			return
		}
	}
}

// skip finds episodes that we already have files for.
func (i *Importer) skip(root *os.Root, plan *Plan) error {
	saved := map[string]bool{}
	if plan.Podcast != nil {
		var err error
		if saved, err = i.Library.SavedIDs(plan.Podcast.PodcastID); err != nil {
			return err
		}
	}
	earlier := earlierFiles{sizes: map[int64]int{}, titles: map[sizedHash]string{}}
	for _, episode := range plan.Episodes {
		if info, err := root.Stat(episode.File); err == nil {
			earlier.sizes[info.Size()]++
		}
	}
	for index := range plan.Episodes {
		episode := &plan.Episodes[index]
		if episode.Match != nil && saved[episode.Match.EpisodeID] {
			episode.Skip = "already saved"
			continue
		}
		if err := i.skipSameAudio(root, plan, episode, earlier); err != nil {
			return err
		}
	}
	return nil
}

type sizedHash struct {
	size int64
	hash string
}

// earlierFiles are those of the archive that we've been through. Only files with
// the same size as another one are worth reading.
type earlierFiles struct {
	sizes  map[int64]int // how many files have each size, including later ones
	titles map[sizedHash]string
}

// skipSameAudio skips an episode if another one has the same file. Otherwise, it
// counts towards the space that the plan needs.
func (i *Importer) skipSameAudio(root *os.Root, plan *Plan, episode *Episode, earlier earlierFiles) error {
	file, err := root.Open(episode.File)
	if err != nil {
		return err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return err
	}
	if plan.Podcast != nil && episode.Match == nil {
		same, err := i.Library.FindSame(plan.Podcast.PodcastID, file)
		if err != nil {
			return err
		}
		if same != "" {
			episode.Skip = fmt.Sprintf("the same audio as %q, which is already saved", same)
			return nil
		}
	}
	if earlier.sizes[info.Size()] > 1 {
		hash, err := hashOf(file)
		if err != nil {
			return err
		}
		key := sizedHash{size: info.Size(), hash: hash}
		if same := earlier.titles[key]; same != "" && episode.Match == nil {
			episode.Skip = fmt.Sprintf("the same audio as %q", same)
			return nil
		}
		earlier.titles[key] = episode.Title
	}
	plan.size += info.Size()
	return nil
}

func hashOf(file io.ReadSeeker) (string, error) {
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return "", err
	}
	hash := sha256.New()
	_, err := io.Copy(hash, file)
	return string(hash.Sum(nil)), err
}
