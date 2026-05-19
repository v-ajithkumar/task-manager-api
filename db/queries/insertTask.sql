-- name: CreateTask :one
insert into tasks(user_id,title,description,status,priority,due_date)
values($1,$2,$3,$4,$5,$6)
RETURNING *;