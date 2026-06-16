-- name: CreateVideoMetadata :one
INSERT INTO video_metadata (
    id,
    provider_id,
    lesson_id,
    title,
    description,
    file_id,
    subtitle_text
) VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING *;

-- name: GetVideoMetadata :one
SELECT * FROM video_metadata
WHERE id = $1 AND provider_id = $2;

-- name: GetVideoMetadataByLesson :one
SELECT * FROM video_metadata
WHERE lesson_id = $1 AND provider_id = $2;

-- name: UpdateVideoMetadata :one
UPDATE video_metadata
SET
    title         = $1,
    description   = $2,
    file_id       = $3,
    subtitle_text = $4,
    updated_at    = NOW()
WHERE id = $5 AND provider_id = $6
RETURNING *;

-- name: DeleteVideoMetadata :exec
DELETE FROM video_metadata
WHERE id = $1 AND provider_id = $2;