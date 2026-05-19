-- name: GetUserByEmailAndPhone :one
SELECT email , phone_number
FROM users
WHERE email = $1
AND phone_number = $2;
