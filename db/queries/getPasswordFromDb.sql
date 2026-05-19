-- name: GetPasswordByEmail :one
SELECT password_hash
FROM users
WHERE email = $1;