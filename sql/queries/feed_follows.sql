-- name: CreateFeedFollow :one
WITH inserted_feed_follow AS (
    INSERT INTO feed_follows (id, user_id, feed_id, created_at, updated_at)
    VALUES (
        $1,
        $2,
        $3,
        $4,
        $5
    )
    RETURNING *
)
SELECT
    inserted_feed_follow.*,
    feeds.name AS feed_name,
    users.name AS user_name
FROM inserted_feed_follow
INNER JOIN feeds ON inserted_feed_follow.feed_id = feeds.id
INNER JOIN users ON inserted_feed_follow.user_id = users.id;

-- name: GetFeedFollowsForUser :many
SELECT u.name AS user_name, f.name AS feed_name, ff.* FROM users u
INNER JOIN feed_follows ff ON u.id = ff.user_id
INNER JOIN feeds f ON ff.feed_id = f.id
WHERE u.name = $1;

-- name: UnfollowFeed :exec
DELETE FROM feed_follows ff
WHERE ff.user_id = $1 AND ff.feed_id = $2;

