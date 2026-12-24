CREATE TABLE users (
    user_id TEXT PRIMARY KEY,
    username TEXT NOT NULL UNIQUE,
    email TEXT UNIQUE,
    password_hash TEXT NOT NULL,
    is_admin BOOLEAN NOT NULL,
    created_at TIMESTAMP NOT NULL
);

CREATE TABLE sessions (
    session_id TEXT PRIMARY KEY,
    user_id TEXT NOT NULL REFERENCES users (user_id) ON DELETE CASCADE,
    token_hash TEXT NOT NULL UNIQUE,
    device_name TEXT NOT NULL,
    lifetime_seconds BIGINT NOT NULL,
    created_at TIMESTAMP NOT NULL,
    last_used_at TIMESTAMP NOT NULL,
    expires_at TIMESTAMP NOT NULL
);

CREATE INDEX idx_sessions_user_id ON sessions (user_id);

CREATE TABLE links (
    token_hash TEXT PRIMARY KEY,
    kind TEXT NOT NULL,
    user_id TEXT REFERENCES users (user_id) ON DELETE CASCADE,
    created_at TIMESTAMP NOT NULL,
    expires_at TIMESTAMP NOT NULL
);

CREATE TABLE podcasts (
    podcast_id TEXT PRIMARY KEY,
    rss TEXT NOT NULL UNIQUE,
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
    created_at TIMESTAMP NOT NULL
);

CREATE INDEX idx_podcasts_next_sync_at ON podcasts (next_sync_at);

CREATE TABLE subscriptions (
    user_id TEXT NOT NULL REFERENCES users (user_id) ON DELETE CASCADE,
    podcast_id TEXT NOT NULL REFERENCES podcasts (podcast_id) ON DELETE CASCADE,
    created_at TIMESTAMP NOT NULL,
    PRIMARY KEY (user_id, podcast_id)
);

CREATE INDEX idx_subscriptions_podcast_id ON subscriptions (podcast_id);

CREATE TABLE episodes (
    episode_id TEXT PRIMARY KEY,
    podcast_id TEXT NOT NULL REFERENCES podcasts (podcast_id) ON DELETE CASCADE,
    guid TEXT NOT NULL,
    title TEXT NOT NULL,
    description TEXT NOT NULL,
    published_at TIMESTAMP NOT NULL,
    duration BIGINT NOT NULL,
    audio_url TEXT NOT NULL,
    image_url TEXT NOT NULL,
    created_at TIMESTAMP NOT NULL,
    UNIQUE (podcast_id, guid)
);

CREATE INDEX idx_episodes_podcast_date ON episodes (podcast_id, published_at, episode_id);
