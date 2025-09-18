CREATE INDEX IF NOT EXISTS idx_event_user_id ON event (user_id);
CREATE INDEX IF NOT EXISTS idx_event_date ON event (date);
CREATE INDEX IF NOT EXISTS idx_event_archived ON event (archived);