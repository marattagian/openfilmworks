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

-- name: ListScenesWithDetailsByProject :many
SELECT
    s.id,
    s.scene_number,
    s.pages,
    s.synopsis,
    s.script_order,
    s.flags,
    st.name as set_name,
    st.int_ext,
    dm.name as day_moment,
    COALESCE(GROUP_CONCAT(c.name, ', '), '') as cast_names
FROM scenes s
LEFT JOIN sets st ON s.set_id = st.id
LEFT JOIN day_moments dm ON s.day_moment_id = dm.id
LEFT JOIN scene_characters sc ON sc.scene_id = s.id
LEFT JOIN characters c ON c.id = sc.character_id
WHERE s.project_id = ?
GROUP BY s.id
ORDER BY s.script_order ASC;

-- name: GetSceneWithDetails :one
SELECT
    s.id,
    s.scene_number,
    s.pages,
    s.synopsis,
    s.flags,
    s.script_order,
    s.set_id,
    s.day_moment_id,
    st.name as set_name,
    st.int_ext,
    st.location_id,
    l.name as location_name,
    dm.name as day_moment
FROM scenes s
LEFT JOIN sets st ON s.set_id = st.id
LEFT JOIN locations l ON st.location_id = l.id
LEFT JOIN day_moments dm ON s.day_moment_id = dm.id
WHERE s.id = ?;
