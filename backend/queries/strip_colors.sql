-- name: UpsertStripColor :one
INSERT INTO strip_colors (id, project_id, int_ext, day_moment_id, color)
VALUES (?, ?, ?, ?, ?)
ON CONFLICT(project_id, int_ext, day_moment_id)
DO UPDATE SET color = excluded.color
RETURNING *;

-- name: ListStripColorsByProject :many
SELECT * FROM strip_colors WHERE project_id = ?;
