-- name: DeleteTask :one
UPDATE tasks
SET deleted_at = NOW()
WHERE task_id = $1 AND deleted_at IS NULL
RETURNING *;