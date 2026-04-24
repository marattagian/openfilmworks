-- name: UpsertStripColor :one
INSERT INTO strip_colors (id, project_id, int_ext, day_moment_id, color)
VALUES (?, ?, ?, ?, ?)
ON CONFLICT(project_id, int_ext, day_moment_id)
DO UPDATE SET color = excluded.color
RETURNING *;

-- name: ListStripColorsByProject :many
SELECT * FROM strip_colors WHERE project_id = ?;

-- name: ListStripColorsWithMomentsByProject :many
SELECT
    sc.id,
    sc.int_ext,
    sc.color,
    dm.id as day_moment_id,
    dm.name as day_moment_name,
    dm.is_default,
    dm.sort_order
FROM strip_colors sc
JOIN day_moments dm ON sc.day_moment_id = dm.id
WHERE sc.project_id = ?
ORDER BY dm.sort_order ASC, sc.int_ext ASC;
