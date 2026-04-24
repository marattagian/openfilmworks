-- name: CreateLocation :one
INSERT INTO locations (id, project_id, name, address, notes)
VALUES (?, ?, ?, ?, ?)
RETURNING *;

-- name: ListLocationsByProject :many
SELECT * FROM locations WHERE project_id = ? ORDER BY name ASC;

-- name: DeleteLocation :exec
DELETE FROM locations WHERE id = ?;
