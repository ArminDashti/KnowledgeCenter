ALTER TABLE entries ADD COLUMN subcategory TEXT NOT NULL DEFAULT '';
CREATE INDEX IF NOT EXISTS idx_entries_subcategory ON entries (subcategory);
