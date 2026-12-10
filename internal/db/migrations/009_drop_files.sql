-- +goose Up
DROP TABLE files;

-- +goose Down
-- Recreate the table and indexes. Previously dropped rows cannot be restored.
CREATE TABLE files (
    id TEXT PRIMARY KEY,
    user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    owner_type TEXT NOT NULL,
    owner_id TEXT NOT NULL,
    type TEXT NOT NULL,
    filename TEXT NOT NULL,
    original_name TEXT,
    mime_type TEXT,
    size INTEGER,
    storage_path TEXT NOT NULL,
    public BOOLEAN DEFAULT true,
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_files_user_id ON files(user_id);
CREATE INDEX idx_files_owner ON files(owner_type, owner_id);
CREATE UNIQUE INDEX idx_files_owner_type ON files(owner_type, owner_id, type) WHERE type IN ('avatar');
