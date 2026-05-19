-- name: GetUserDataByEmail :one
SELECT 
    u.user_id,
    u.name,
    u.email,
    u.phone_number,
    u.date_of_birth,
    r.role_id,
    r.role_name
FROM users u
JOIN roles r
ON u.role_id = r.role_id
WHERE u.email = $1;