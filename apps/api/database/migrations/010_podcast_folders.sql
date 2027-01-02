-- The address is empty if nobody knows it, so it's only unique otherwise. Changing that takes a new table.
CREATE TABLE new_podcasts (
    podcast_id TEXT PRIMARY KEY,
    rss TEXT NOT NULL,
    title TEXT NOT NULL,
    author TEXT NOT NULL,
    description TEXT NOT NULL,
    image_url TEXT NOT NULL,
    etag TEXT NOT NULL,
    last_modified TEXT NOT NULL,
    last_sync_at TIMESTAMP,
    last_sync_error TEXT NOT NULL,
    failure_count BIGINT NOT NULL,
    next_sync_at TIMESTAMP NOT NULL,
    created_at TIMESTAMP NOT NULL,
    save_mode TEXT NOT NULL DEFAULT 'off',
    save_mode_since TIMESTAMP,
    moved_to TEXT NOT NULL DEFAULT '',
    moved_since TIMESTAMP,
    check_feed BOOLEAN NOT NULL DEFAULT TRUE,
    folder TEXT NOT NULL DEFAULT '',
    cover_path TEXT NOT NULL DEFAULT '',
    cover_from TEXT NOT NULL DEFAULT '',
    cover_tried_at TIMESTAMP
);

INSERT INTO new_podcasts (podcast_id, rss, title, author, description, image_url, etag, last_modified, last_sync_at,
    last_sync_error, failure_count, next_sync_at, created_at, save_mode, save_mode_since, moved_to, moved_since)
SELECT podcast_id, rss, title, author, description, image_url, etag, last_modified, last_sync_at,
    last_sync_error, failure_count, next_sync_at, created_at, save_mode, save_mode_since, moved_to, moved_since
FROM podcasts;

DROP TABLE podcasts;

ALTER TABLE new_podcasts RENAME TO podcasts;

CREATE INDEX idx_podcasts_next_sync_at ON podcasts (next_sync_at);

CREATE UNIQUE INDEX idx_podcasts_rss ON podcasts (rss) WHERE rss <> '';

CREATE UNIQUE INDEX idx_podcasts_folder ON podcasts (folder) WHERE folder <> '';

ALTER TABLE saved_episodes ADD COLUMN image_path TEXT NOT NULL DEFAULT '';

ALTER TABLE saved_episodes ADD COLUMN image_tried_at TIMESTAMP;
