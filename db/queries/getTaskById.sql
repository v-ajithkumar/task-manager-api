-- name: GetTaskByID :one
SELECT
    task_id,
    title,
    description,
    status,
    priority,
    due_date,
    created_at,
    updated_at,
    deleted_at,
    created_by,
    assigned_to
FROM tasks
WHERE task_id = $1
AND deleted_at IS NULL
FOR UPDATE;