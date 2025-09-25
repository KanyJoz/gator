-- name: CreatePost :one
INSERT INTO posts (id, feed_id, url, title, description, published_at, created_at, updated_at)
VALUES (
    $1,
    $2,
    $3,
    $4,
    $5,
    $6,
    $7,
    $8
)
RETURNING *;

-- name: GetPost :one
SELECT p.* FROM posts p
INNER JOIN feeds f ON f.id = p.feed_id
INNER JOIN users u ON f.user_id = u.id
WHERE u.id = $1;