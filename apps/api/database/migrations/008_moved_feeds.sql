ALTER TABLE podcasts ADD COLUMN moved_to TEXT NOT NULL DEFAULT '';

ALTER TABLE podcasts ADD COLUMN moved_since TIMESTAMP;

-- Other apps and directories may still use these, so adding one finds the same podcast.
CREATE TABLE old_feeds (
    rss TEXT PRIMARY KEY,
    podcast_id TEXT NOT NULL REFERENCES podcasts (podcast_id) ON DELETE CASCADE
);
