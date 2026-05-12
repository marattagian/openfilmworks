-- name: CreateSceneCharacter :exec
INSERT OR IGNORE INTO scene_characters (scene_id, character_id)
VALUES (?, ?);

-- name: ListCharactersByScene :many
SELECT c.* FROM characters c
JOIN scene_characters sc ON c.id = sc.character_id
WHERE sc.scene_id = ?
ORDER BY c.name ASC;

-- name: DeleteSceneCharacters :exec
DELETE FROM scene_characters WHERE scene_id = ?;

-- name: DeleteSceneCharacter :exec
DELETE FROM scene_characters WHERE scene_id = ? AND character_id = ?;
