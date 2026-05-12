-- name: ListCategoriesByProject :many
SELECT * FROM element_categories WHERE project_id = ? ORDER BY name ASC;

-- name: CreateCategory :one
INSERT INTO element_categories (id, project_id, name, color)
VALUES (?, ?, ?, ?)
RETURNING *;

-- name: UpdateCategory :one
UPDATE element_categories SET name = ?, color = ? WHERE id = ?
RETURNING *;

-- name: DeleteCategory :exec
DELETE FROM element_categories WHERE id = ?;
