-- name: CreateChirp :one
INSERT INTO chirps(body, user_id)
VALUES ($1, $2)
RETURNING *;

-- name: GetAllChirps :many
SELECT * FROM chirps
ORDER BY created_at ASC;

-- name: GetChirp :one
SELECT * FROM chirps
WHERE id = $1;

-- name: DeleteChirpById :exec
DELETE FROM chirps
WHERE id = $1;

-- name: GetChirpsByUser :many
select * from chirps
where user_id = $1
ORDER BY created_at asc;
