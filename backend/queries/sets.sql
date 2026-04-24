-- name: CreateSet :one
INSERT INTO sets (id, project_id, location_id, name, int_ext)
VALUES (?, ?, ?, ?, ?)
RETURNING *;

-- name: ListSetsByProject :many
SELECT * FROM sets WHERE project_id = ? ORDER BY name ASC;

-- name: GetSet :one
SELECT * FROM sets WHERE id = ?;

-- name: UpdateSet :one
UPDATE sets SET location_id = ?, name = ?, int_ext = ?
WHERE id = ?
RETURNING *;

-- name: DeleteSet :exec
DELETE FROM sets WHERE id = ?;
