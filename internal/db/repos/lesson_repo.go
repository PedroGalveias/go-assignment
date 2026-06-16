package repos

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"course-service/internal/db/models"
	"course-service/internal/sqlc"
)

type LessonRepo interface {
	Create(ctx context.Context, lesson *models.Lesson) (*models.Lesson, error)
	GetByID(ctx context.Context, id, providerID string) (*models.Lesson, error)
	ListByChapter(ctx context.Context, chapterID, providerID string) ([]*models.Lesson, error)
	Update(ctx context.Context, lesson *models.Lesson) (*models.Lesson, error)
	Delete(ctx context.Context, id, providerID string) error
}

type lessonRepo struct {
	q *sqlc.Queries
}

func NewLessonRepo(q *sqlc.Queries) LessonRepo {
	return &lessonRepo{q: q}
}

// toLessonModel converts a sqlc generated Lesson into a domain Lesson.
func toLessonModel(l sqlc.Lesson) *models.Lesson {
	return &models.Lesson{
		ID:         fromPgUUID(l.ID),
		ProviderID: fromPgUUID(l.ProviderID),
		ChapterID:  fromPgUUID(l.ChapterID),
		Title:      l.Title,
		Position:   l.Position,
		CreatedAt:  l.CreatedAt.Time,
		UpdatedAt:  l.UpdatedAt.Time,
	}
}

func (r *lessonRepo) Create(ctx context.Context, lesson *models.Lesson) (*models.Lesson, error) {
	providerID, err := toPgUUID(lesson.ProviderID)
	if err != nil {
		return nil, err
	}
	chapterID, err := toPgUUID(lesson.ChapterID)
	if err != nil {
		return nil, err
	}

	row, err := r.q.CreateLesson(ctx, sqlc.CreateLessonParams{
		ID:         pgtype.UUID{Bytes: uuid.New(), Valid: true},
		ProviderID: providerID,
		ChapterID:  chapterID,
		Title:      lesson.Title,
		Position:   lesson.Position,
	})
	if err != nil {
		return nil, err
	}

	return toLessonModel(row), nil
}

func (r *lessonRepo) GetByID(ctx context.Context, id, providerID string) (*models.Lesson, error) {
	lessonID, err := toPgUUID(id)
	if err != nil {
		return nil, err
	}
	provID, err := toPgUUID(providerID)
	if err != nil {
		return nil, err
	}

	row, err := r.q.GetLesson(ctx, sqlc.GetLessonParams{
		ID:         lessonID,
		ProviderID: provID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	return toLessonModel(row), nil
}

func (r *lessonRepo) ListByChapter(ctx context.Context, chapterID, providerID string) ([]*models.Lesson, error) {
	chapID, err := toPgUUID(chapterID)
	if err != nil {
		return nil, err
	}
	provID, err := toPgUUID(providerID)
	if err != nil {
		return nil, err
	}

	rows, err := r.q.ListLessonsByChapter(ctx, sqlc.ListLessonsByChapterParams{
		ChapterID:  chapID,
		ProviderID: provID,
	})
	if err != nil {
		return nil, err
	}

	lessons := make([]*models.Lesson, 0, len(rows))
	for _, row := range rows {
		lessons = append(lessons, toLessonModel(row))
	}

	return lessons, nil
}

func (r *lessonRepo) Update(ctx context.Context, lesson *models.Lesson) (*models.Lesson, error) {
	lessonID, err := toPgUUID(lesson.ID)
	if err != nil {
		return nil, err
	}
	provID, err := toPgUUID(lesson.ProviderID)
	if err != nil {
		return nil, err
	}

	row, err := r.q.UpdateLesson(ctx, sqlc.UpdateLessonParams{
		Title:      lesson.Title,
		Position:   lesson.Position,
		ID:         lessonID,
		ProviderID: provID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	return toLessonModel(row), nil
}

func (r *lessonRepo) Delete(ctx context.Context, id, providerID string) error {
	lessonID, err := toPgUUID(id)
	if err != nil {
		return err
	}
	provID, err := toPgUUID(providerID)
	if err != nil {
		return err
	}

	return r.q.DeleteLesson(ctx, sqlc.DeleteLessonParams{
		ID:         lessonID,
		ProviderID: provID,
	})
}
