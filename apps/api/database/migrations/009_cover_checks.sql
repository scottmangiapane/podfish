-- What's needed to ask whether a cover has changed. The covers themselves are files.
CREATE TABLE covers (
    url TEXT PRIMARY KEY,
    etag TEXT NOT NULL,
    last_modified TEXT NOT NULL,
    checked_at TIMESTAMP NOT NULL,
    version INTEGER NOT NULL DEFAULT 0
);
