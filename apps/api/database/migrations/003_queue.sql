CREATE TABLE queue_items (
    user_id TEXT NOT NULL REFERENCES users (user_id) ON DELETE CASCADE,
    episode_id TEXT NOT NULL REFERENCES episodes (episode_id) ON DELETE CASCADE,
    position BIGINT NOT NULL,
    PRIMARY KEY (user_id, episode_id)
);

CREATE INDEX idx_queue_items_episode_id ON queue_items (episode_id);

ALTER TABLE users ADD COLUMN queue_version BIGINT NOT NULL DEFAULT 0;

ALTER TABLE subscriptions ADD COLUMN hide_new BOOLEAN NOT NULL DEFAULT FALSE;
