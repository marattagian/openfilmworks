-- name: CreateScene :one
INSERT INTO scenes (id, project_id, set_id, scene_number, day_moment_id, pages, synopsis, flags, script_order)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
RETURNING *;

-- name: GetScene :one
SELECT * FROM scenes WHERE id = ?;

-- name: ListScenesByProject :many
SELECT * FROM scenes
WHERE project_id = ?
ORDER BY script_order ASC;

-- name: UpdateScene :one
UPDATE scenes
SET set_id = ?, scene_number = ?, day_moment_id = ?, pages = ?, synopsis = ?, flags = ?
WHERE id = ?
RETURNING *;

-- name: UpdateSceneOrder :exec
UPDATE scenes SET script_order = ? WHERE id = ?;

-- name: DeleteScene :exec
DELETE FROM scenes WHERE id = ?;
