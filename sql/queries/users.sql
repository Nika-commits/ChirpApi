-- name: CreateUser :one
INSERT INTO users(id, email, hashed_password, created_at, updated_at)
VALUES(
    gen_random_uuid(),
    $1,
    $2,
    NOW(),
    NOW()
)
RETURNING *;

-- name: DeleteUsers :exec
DELETE FROM users;

-- name: SearchUserByEmail :one
SELECT * FROM users
WHERE email = $1;
