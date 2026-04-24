-- name: CreateDayMoment :one
INSERT INTO day_moments (id, project_id, name, is_default, sort_order)
VALUES (?, ?, ?, ?, ?)
RETURNING *;

-- name: ListDayMomentsByProject :many
SELECT * FROM day_moments
WHERE project_id = ?
ORDER BY sort_order ASC;

-- name: DeleteDayMoment :exec
DELETE FROM day_moments WHERE id = ?;
