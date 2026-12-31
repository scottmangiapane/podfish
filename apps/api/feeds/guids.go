package feeds

import (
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
	for _, episode := range saved {
		known[episode.GUID] = true
		if inFeed[episode.GUID] {
			continue
		}
		for _, key := range episodeKeys(episode) {
			missing[key] = append(missing[key], episode.EpisodeID)
		}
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
			err := tx.Model(&models.Episode{}).Where("episode_id = ?", ids[0]).Update("guid", episode.GUID).Error
			if err != nil {
				return err
			}
			break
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
