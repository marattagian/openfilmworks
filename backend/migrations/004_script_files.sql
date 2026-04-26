CREATE TABLE script_files (
    id         TEXT PRIMARY KEY,
    project_id TEXT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    filename   TEXT NOT NULL,
    format     TEXT NOT NULL CHECK(format IN ('fdx', 'fountain', 'pdf')),
    content    BLOB NOT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_script_files_project ON script_files(project_id);
