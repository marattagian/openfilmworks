-- name: CreateCharacter :one
INSERT INTO characters (id, project_id, name, is_featured)
VALUES (?, ?, ?, 1)
RETURNING *;

-- name: ListCharactersByProject :many
SELECT * FROM characters WHERE project_id = ? ORDER BY name ASC;

-- name: DeleteCharacter :exec
DELETE FROM characters WHERE id = ?;
