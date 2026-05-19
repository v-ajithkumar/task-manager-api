-- name: GetTaskByID :one
SELECT *
FROM tasks
WHERE task_id = $1 AND deleted_at IS NULL;