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

-- name: CreateRefreshToken :one
INSERT INTO refresh_tokens(token, user_id, expires_at)
VALUES(
    $1,
    $2,
    $3
)
RETURNING *;

-- name: GetUserFromRefreshToken :one
SELECT users.* FROM users
JOIN refresh_tokens
on users.id = refresh_tokens.user_id
where refresh_tokens.token = $1
and refresh_tokens.revoked_at IS NULL
and refresh_tokens.expires_at > NOW();

-- name: RevokeRefreshToken :exec
UPDATE refresh_tokens
SET revoked_at = NOW(), updated_at = NOW()
WHERE token = $1;

-- name: UpdateUserEmailAndPassword :one
UPDATE users
SET
email = $1,
hashed_password = $2,
updated_at = NOW()
WHERE id = $3
RETURNING *;

-- name: UpgradeUserToChirpyRed :one
UPDATE users
SET
is_chirpy_red = TRUE,
updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: DowngradeUserFromChirpyRed :one
UPDATE users
SET
is_chirpy_red = FALSE,
updated_at = NOW()
WHERE id = $1
RETURNING *;
