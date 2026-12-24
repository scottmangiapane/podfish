CREATE TABLE progress (
    user_id TEXT NOT NULL REFERENCES users (user_id) ON DELETE CASCADE,
    episode_id TEXT NOT NULL REFERENCES episodes (episode_id) ON DELETE CASCADE,
    position BIGINT NOT NULL,
    played BOOLEAN NOT NULL,
    updated_at TIMESTAMP NOT NULL,
    version BIGINT NOT NULL,
    PRIMARY KEY (user_id, episode_id)
);

CREATE INDEX idx_progress_user_version ON progress (user_id, version);

CREATE INDEX idx_progress_episode_id ON progress (episode_id);

ALTER TABLE users ADD COLUMN progress_version BIGINT NOT NULL DEFAULT 0;
