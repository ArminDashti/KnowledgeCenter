CREATE TABLE IF NOT EXISTS imports (
    id TEXT PRIMARY KEY,
    url TEXT NOT NULL,
    host TEXT NOT NULL,
    category TEXT NOT NULL DEFAULT 'tech',
    status TEXT NOT NULL DEFAULT 'pending',
    error_message TEXT NOT NULL DEFAULT '',
    created_at INTEGER NOT NULL,
    updated_at INTEGER NOT NULL,
    scraped_at INTEGER
);

CREATE INDEX IF NOT EXISTS idx_imports_created_at ON imports (created_at DESC);
CREATE INDEX IF NOT EXISTS idx_imports_status ON imports (status);
CREATE INDEX IF NOT EXISTS idx_imports_category ON imports (category);

CREATE TABLE IF NOT EXISTS entries (
    id TEXT PRIMARY KEY,
    import_id TEXT NOT NULL REFERENCES imports (id) ON DELETE CASCADE,
    category TEXT NOT NULL,
    url TEXT NOT NULL DEFAULT '',
    title TEXT NOT NULL DEFAULT '',
    text TEXT NOT NULL DEFAULT '',
    html TEXT NOT NULL DEFAULT '',
    created_at INTEGER NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_entries_category_created ON entries (category, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_entries_import ON entries (import_id);

CREATE TABLE IF NOT EXISTS scrape_profiles (
    id TEXT PRIMARY KEY,
    host TEXT NOT NULL UNIQUE,
    title_selector TEXT NOT NULL DEFAULT 'h1',
    content_selector TEXT NOT NULL DEFAULT 'article, main, body',
    link_selector TEXT NOT NULL DEFAULT '',
    exclude_selector TEXT NOT NULL DEFAULT '',
    created_at INTEGER NOT NULL,
    updated_at INTEGER NOT NULL
);
