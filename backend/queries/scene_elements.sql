-- name: ListSceneElements :many
SELECT 
    se.scene_id,
    se.element_id,
    se.notes,
    e.name AS element_name,
    e.category_id,
    ec.name AS category_name,
    ec.color AS category_color
FROM scene_elements se
JOIN elements e ON e.id = se.element_id
JOIN element_categories ec ON ec.id = e.category_id
WHERE se.scene_id = ?
ORDER BY ec.name, e.name;

-- name: AddSceneElement :exec
INSERT OR IGNORE INTO scene_elements (scene_id, element_id, notes)
VALUES (?, ?, ?);

-- name: RemoveSceneElement :exec
DELETE FROM scene_elements WHERE scene_id = ? AND element_id = ?;

-- name: UpdateSceneElementNotes :exec
UPDATE scene_elements SET notes = ? WHERE scene_id = ? AND element_id = ?;
