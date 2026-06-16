package repos

import "course-service/internal/sqlc"

type Container struct {
	Course        CourseRepo
	Chapter       ChapterRepo
	Lesson        LessonRepo
	VideoMetadata VideoMetadataRepo
}

func NewContainer(q *sqlc.Queries) *Container {
	return &Container{
		Course:        NewCourseRepo(q),
		Chapter:       NewChapterRepo(q),
		Lesson:        NewLessonRepo(q),
		VideoMetadata: NewVideoMetadataRepo(q),
	}
}
