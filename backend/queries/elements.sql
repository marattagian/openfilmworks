-- name: ListElementsByProject :many
SELECT * FROM elements WHERE project_id = ? ORDER BY name ASC;

-- name: ListElementsByCategory :many
SELECT * FROM elements WHERE category_id = ? ORDER BY name ASC;

-- name: CreateElement :one
INSERT INTO elements (id, project_id, category_id, name, notes)
VALUES (?, ?, ?, ?, ?)
RETURNING *;

-- name: UpdateElement :one
UPDATE elements SET name = ?, notes = ?, category_id = ? WHERE id = ?
RETURNING *;

-- name: DeleteElement :exec
DELETE FROM elements WHERE id = ?;
