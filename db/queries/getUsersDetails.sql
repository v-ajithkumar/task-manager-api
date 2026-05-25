-- name: GetUserByUserID :one
SELECT
    user_id,
    role_id,
    name,
    email,
    password_hash,
    phone_number,
    date_of_birth,
    created_at,
    team_id
FROM users
WHERE user_id = @user_id;