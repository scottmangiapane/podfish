-- SQLite can't drop a unique column, so this replaces the table.
CREATE TABLE new_users (
    user_id TEXT PRIMARY KEY,
    username TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    is_admin BOOLEAN NOT NULL,
    created_at TIMESTAMP NOT NULL,
    progress_version BIGINT NOT NULL DEFAULT 0,
    queue_version BIGINT NOT NULL DEFAULT 0
);

INSERT INTO new_users (user_id, username, password_hash, is_admin, created_at, progress_version, queue_version)
SELECT user_id, username, password_hash, is_admin, created_at, progress_version, queue_version FROM users;

DROP TABLE users;

ALTER TABLE new_users RENAME TO users;
