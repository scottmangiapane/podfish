ALTER TABLE users ADD COLUMN is_trusted BOOLEAN NOT NULL DEFAULT FALSE;

ALTER TABLE podcasts ADD COLUMN save_mode TEXT NOT NULL DEFAULT 'off';

ALTER TABLE podcasts ADD COLUMN save_mode_since TIMESTAMP;

ALTER TABLE episodes ADD COLUMN in_feed BOOLEAN NOT NULL DEFAULT TRUE;

-- A row can be waiting for a download, have a file, or both while it's saved again.
CREATE TABLE saved_episodes (
    episode_id TEXT PRIMARY KEY REFERENCES episodes (episode_id) ON DELETE CASCADE,
    is_manual BOOLEAN NOT NULL,
    next_attempt_at TIMESTAMP,
    attempts BIGINT NOT NULL,
    error TEXT NOT NULL,
    path TEXT NOT NULL,
    content_type TEXT NOT NULL,
    size BIGINT NOT NULL,
    saved_at TIMESTAMP
);

CREATE INDEX idx_saved_episodes_next_attempt_at ON saved_episodes (next_attempt_at);
