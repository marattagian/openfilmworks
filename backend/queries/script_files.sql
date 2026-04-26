-- name: SaveScriptFile :one
INSERT INTO script_files (id, project_id, filename, format, content)
VALUES (?, ?, ?, ?, ?)
RETURNING id, project_id, filename, format, created_at;

-- name: GetScriptFile :one
SELECT id, project_id, filename, format, content, created_at
FROM script_files
WHERE project_id = ?
ORDER BY created_at DESC
LIMIT 1;

-- name: GetScriptFileMeta :one
SELECT id, project_id, filename, format, created_at
FROM script_files
WHERE project_id = ?
ORDER BY created_at DESC
LIMIT 1;

-- name: DeleteScriptFiles :exec
DELETE FROM script_files WHERE project_id = ?;
