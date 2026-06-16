-- name: CreateCourse :one
INSERT INTO courses (
    id,
    provider_id,
    title,
    description
) VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: GetCourse :one
SELECT * FROM courses
WHERE id = $1 AND provider_id = $2;

-- name: ListCourses :many
SELECT * FROM courses
WHERE provider_id = $1
ORDER BY created_at DESC;

-- name: UpdateCourse :one
UPDATE courses
SET
    title       = $1,
    description = $2,
    updated_at  = NOW()
WHERE id = $3 AND provider_id = $4
RETURNING *;

-- name: DeleteCourse :exec
DELETE FROM courses
WHERE id = $1 AND provider_id = $2;