-- name: CreateLesson :one
INSERT INTO lessons (
    id,
    provider_id,
    chapter_id,
    title,
    position
) VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: GetLesson :one
SELECT * FROM lessons
WHERE id = $1 AND provider_id = $2;

-- name: ListLessonsByChapter :many
SELECT * FROM lessons
WHERE chapter_id = $1 AND provider_id = $2
ORDER BY position ASC;

-- name: UpdateLesson :one
UPDATE lessons
SET
    title      = $1,
    position   = $2,
    updated_at = NOW()
WHERE id = $3 AND provider_id = $4
RETURNING *;

-- name: DeleteLesson :exec
DELETE FROM lessons
WHERE id = $1 AND provider_id = $2;