ALTER TABLE groups ADD COLUMN conversation_id TEXT;

ALTER TABLE group_events ADD COLUMN location TEXT NOT NULL DEFAULT '';
ALTER TABLE group_events ADD COLUMN online INTEGER NOT NULL DEFAULT 0;
ALTER TABLE group_events ADD COLUMN ends_at TEXT;
ALTER TABLE group_events ADD COLUMN starts_at TEXT;

-- Copy event_at to starts_at for existing rows
UPDATE group_events SET starts_at = event_at WHERE starts_at IS NULL OR starts_at = '';

ALTER TABLE comments ADD COLUMN parent_id INTEGER;
