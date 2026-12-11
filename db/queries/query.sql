-- name: CreateUser :one
INSERT INTO users (email, password_hash) VALUES ($1, $2) RETURNING id; -- user_id が欲しいため

-- name: CreateToken :exec
INSERT INTO user_activations (user_id, token_hash, expires_at) VALUES ($1, $2, $3);

-- name: FindEmailActivationByTokenHash :one
SELECT user_id, token_hash, expires_at
FROM user_activations
WHERE token_hash = $1;

-- name: MarkEmailAsVerified :exec
UPDATE users
SET email_verified_at = NOW()
WHERE id = $1;

-- name: GetUserByEmail :one
SELECT id, password_hash, email_verified_at
FROM users
WHERE email = $1;

-- name: CreatePost :exec
INSERT INTO posts (content, user_id) VALUES ($1, $2);

-- name: ListPosts :many
SELECT posts.*, COUNT(DISTINCT likes.post_id) AS like_count, COUNT(DISTINCT retweets.post_id) AS retweet_count
FROM posts
LEFT JOIN likes ON posts.id = likes.post_id
LEFT JOIN retweets ON posts.id = retweets.post_id
GROUP BY posts.id
ORDER BY id
LIMIT $1
OFFSET $2;

-- name: GetPostByID :one
SELECT posts.*, COUNT(DISTINCT likes.post_id) AS like_count, COUNT(DISTINCT retweets.post_id) AS retweet_count
FROM posts
LEFT JOIN likes ON posts.id = likes.post_id
LEFT JOIN retweets ON posts.id = retweets.post_id
WHERE id = $1
GROUP BY posts.id;

-- name: LikePost :execrows
INSERT INTO likes (user_id, post_id)
VALUES ($1, $2)
ON CONFLICT (user_id, post_id) DO NOTHING;


-- name: UnlikePost :exec
DELETE FROM likes
WHERE user_id = $1 AND post_id = $2;

-- name: GetUser :one
SELECT *
FROM users
WHERE id = $1;

-- name: RetweetPost :execrows
INSERT INTO retweets (user_id, post_id)
VALUES ($1, $2)
ON CONFLICT (user_id, post_id) DO NOTHING;

-- name: UnretweetPost :exec
DELETE FROM retweets
WHERE user_id = $1 AND post_id = $2;

-- name: ListRetweet :many
SELECT posts.*
FROM retweets
INNER JOIN posts ON retweets.post_id = posts.id
WHERE retweets.user_id = $1
ORDER BY retweets.created_at DESC
LIMIT $2
OFFSET $3;

-- name: FollowUser :execrows
INSERT INTO follows (follower_id, followee_id)
VALUES ($1, $2)
ON CONFLICT (follower_id, followee_id) DO NOTHING;

-- name: UnfollowUser :exec
DELETE FROM follows
WHERE follower_id = $1 AND followee_id = $2;

-- name: ListFollowing :many
SELECT *
FROM users
WHERE id IN (SELECT followee_id FROM follows WHERE follower_id = $1)
ORDER BY id
LIMIT $2
OFFSET $3;

-- name: ListFollower :many
SELECT *
FROM users
WHERE id IN (SELECT follower_id FROM follows WHERE followee_id = $1)
ORDER BY id
LIMIT $2
OFFSET $3;

-- name: BookmarkTweet :execrows
INSERT INTO bookmarks (user_id, post_id)
VALUES ($1, $2)
ON CONFLICT (user_id, post_id) DO NOTHING;

-- name: UnbookmarkTweet :exec
DELETE FROM bookmarks
WHERE user_id = $1 AND post_id = $2;

-- name: ListBookmarks :many
SELECT posts.*
FROM posts
LEFT JOIN bookmarks ON bookmarks.post_id = posts.id
WHERE $1 = bookmarks.user_id;

-- name: CreateGroup :one
INSERT INTO groups (name, created_by)
VALUES ($1, $2)
RETURNING id;

-- name: CreateMessage :exec
INSERT INTO messages (sender_id, group_id, content)
VALUES ($1, $2, $3);

-- name: ListMessagesByUserID :many
SELECT *
FROM messages
WHERE messages.group_id IN (
    SELECT group_id
    FROM group_members
    WHERE user_id = $1
)
ORDER BY id
LIMIT $2
OFFSET $3;

-- name: ListGroups :many
SELECT groups.*, group_members.user_id
FROM groups
INNER JOIN group_members ON groups.id = group_members.group_id
WHERE groups.id IN (SELECT group_id FROM group_members WHERE group_members.user_id = $1);

-- name: DeleteUser :exec
DELETE FROM users
WHERE id = $1;

-- name: JoinGroup :execrows
INSERT INTO group_members (group_id, user_id)
VALUES ($1, $2)
ON CONFLICT (group_id, user_id) DO NOTHING;

-- name: LeaveGroup :exec
DELETE FROM group_members
WHERE group_id = $1 AND user_id = $2;
