-- name: CreateUser :execresult
INSERT INTO users (name, email) VALUES (?, ?);

-- name: GetUser :one
SELECT * FROM users WHERE id = ? AND deleted_at IS NULL;

-- name: ListUsers :many
SELECT * FROM users WHERE deleted_at IS NULL ORDER BY id;

-- name: ListUsersWithPage :many
SELECT * FROM users WHERE deleted_at IS NULL ORDER BY id LIMIT ? OFFSET ?;

-- name: CountUsers :one
SELECT COUNT(*) FROM users WHERE deleted_at IS NULL;

-- name: UpdateUser :exec
UPDATE users SET name = ?, email = ? WHERE id = ? AND deleted_at IS NULL;

-- name: DeleteUser :exec
UPDATE users SET deleted_at = NOW() WHERE id = ?;
