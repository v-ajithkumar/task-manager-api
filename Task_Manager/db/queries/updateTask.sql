-- name: UpdateTask :one
UPDATE tasks
SET
    title = $2,
    description = $3,
    status = $4,
    priority = $5,
    due_date = $6,
    updated_at = NOW()
WHERE task_id = $1 AND deleted_at IS NULL
RETURNING *;