-- name: CreateUser :one
INSERT INTO users (role_id ,name, email, password_hash, phone_number, date_of_birth)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;