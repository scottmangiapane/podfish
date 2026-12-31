-- Separate from updated_at, because marking an episode as played isn't listening to it.
ALTER TABLE progress ADD COLUMN listened_at TIMESTAMP;

UPDATE progress SET listened_at = updated_at WHERE position > 0;
