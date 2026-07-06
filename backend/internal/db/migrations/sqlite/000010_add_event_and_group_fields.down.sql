ALTER TABLE groups DROP COLUMN conversation_id;
ALTER TABLE group_events DROP COLUMN location;
ALTER TABLE group_events DROP COLUMN online;
ALTER TABLE group_events DROP COLUMN ends_at;
ALTER TABLE group_events DROP COLUMN starts_at;
ALTER TABLE comments DROP COLUMN parent_id;
