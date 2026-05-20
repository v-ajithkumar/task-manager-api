-- name: CreateTask :one
insert into tasks(title,description,status,priority,due_date,created_by,assigned_to)
values($1,$2,$3,$4,$5,$6,$7)
RETURNING *;