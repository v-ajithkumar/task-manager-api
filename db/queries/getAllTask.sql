-- name: GetAllTasks :many
SELECT
    task_id,
    created_by,
    assigned_to,
    title,
    description,
    status,
    priority,
    due_date,
    created_at,
    updated_at
FROM tasks
WHERE deleted_at IS NULL
ORDER BY created_at DESC;