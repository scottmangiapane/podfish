package feeds

import (
	"slices"
	"strings"

	"gorm.io/gorm"

	"podfish/api/models"
)

type episodeKey struct {
	publishedAt int64
	field       string
	value       string
}

// updateGUIDs is for publishers that change the IDs of old episodes, such as when
// they move to another host. Without it, there would be a second copy of each one
// that nobody has listened to.
func updateGUIDs(tx *gorm.DB, podcastID string, episodes []models.Episode) error {
	var saved []models.Episode
	err := tx.Select("episode_id", "guid", "title", "audio_url", "published_at").
		Where("podcast_id = ?", podcastID).Find(&saved).Error
	if err != nil {
		return err
	}
	inFeed, known := map[string]bool{}, map[string]bool{}
	for _, episode := range episodes {
		inFeed[episode.GUID] = true
	}
	missing := map[episodeKey][]string{}
	var unknown []models.Episode
	for _, episode := range saved {
		known[episode.GUID] = true
		if inFeed[episode.GUID] {
			continue
		}
		if strings.HasPrefix(episode.GUID, models.UnknownGUID) {
			unknown = append(unknown, episode)
		}
		for _, key := range episodeKeys(episode) {
			missing[key] = append(missing[key], episode.EpisodeID)
		}
	}

	update := func(episodeID, guid string) error {
		known[guid] = true
		return tx.Model(&models.Episode{}).Where("episode_id = ?", episodeID).Update("guid", guid).Error
	}
	used := map[string]bool{}
	for _, episode := range episodes {
		if known[episode.GUID] || episode.PublishedAt.IsZero() {
			continue
		}
		for _, key := range episodeKeys(episode) {
			ids := missing[key]
			if len(ids) != 1 || used[ids[0]] { // A wrong guess would be worse than a second copy.
				continue
			}
			used[ids[0]] = true
			if err := update(ids[0], episode.GUID); err != nil {
				return err
			}
			break
		}
	}

	// Imported episodes may only have a day instead of an exact time.
	episodes = slices.DeleteFunc(slices.Clone(episodes), func(episode models.Episode) bool { return known[episode.GUID] })
	for _, episode := range unknown {
		if used[episode.EpisodeID] {
			continue
		}
		matches := FindSimilar(episodes, episode.Title, episode.PublishedAt)
		if len(matches) != 1 || len(FindSimilar(unknown, matches[0].Title, matches[0].PublishedAt)) != 1 {
			continue
		}
		if err := update(episode.EpisodeID, matches[0].GUID); err != nil {
			return err
		}
	}
	return nil
}

// episodeKeys always include the date, because some podcasts use the same title or
// address for every episode.
func episodeKeys(episode models.Episode) []episodeKey {
	publishedAt := episode.PublishedAt.Unix()
	keys := []episodeKey{{publishedAt, "audio", episode.AudioURL}}
	if episode.Title != "" {
		keys = append(keys, episodeKey{publishedAt, "title", episode.Title})
	}
	return keys
}
