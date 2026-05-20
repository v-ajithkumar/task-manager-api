-- name: GetTasksByAssignedUser :many
SELECT
    task_id,
    created_by,
    title,
    description,
    status,
    priority,
    due_date,
    created_at,
    updated_at,
    assigned_to
FROM tasks
WHERE assigned_to = $1
AND deleted_at IS NULL
ORDER BY created_at DESC
LIMIT $2
OFFSET $3;