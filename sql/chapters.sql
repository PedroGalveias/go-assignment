-- name: CreateChapter :one
INSERT INTO chapters (
    id,
    provider_id,
    course_id,
    parent_chapter_id,
    title,
    position
) VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: GetChapter :one
SELECT * FROM chapters
WHERE id = $1 AND provider_id = $2;

-- name: ListChaptersByCourse :many
SELECT * FROM chapters
WHERE course_id = $1 AND provider_id = $2
ORDER BY position ASC;

-- name: UpdateChapter :one
UPDATE chapters
SET
    title             = $1,
    position          = $2,
    parent_chapter_id = $3,
    updated_at        = NOW()
WHERE id = $4 AND provider_id = $5
RETURNING *;

-- name: DeleteChapter :exec
DELETE FROM chapters
WHERE id = $1 AND provider_id = $2;