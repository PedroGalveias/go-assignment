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

type ChapterRepo interface {
	Create(ctx context.Context, chapter *models.Chapter) (*models.Chapter, error)
	GetByID(ctx context.Context, id, providerID string) (*models.Chapter, error)
	ListByCourse(ctx context.Context, courseID, providerID string) ([]*models.Chapter, error)
	Update(ctx context.Context, chapter *models.Chapter) (*models.Chapter, error)
	Delete(ctx context.Context, id, providerID string) error
}

type chapterRepo struct {
	q *sqlc.Queries
}

func NewChapterRepo(q *sqlc.Queries) ChapterRepo {
	return &chapterRepo{q: q}
}

// toChapterModel converts a sqlc generated Chapter into a domain Chapter.
func toChapterModel(c sqlc.Chapter) *models.Chapter {
	return &models.Chapter{
		ID:              fromPgUUID(c.ID),
		ProviderID:      fromPgUUID(c.ProviderID),
		CourseID:        fromPgUUID(c.CourseID),
		ParentChapterID: fromPgUUIDPtr(c.ParentChapterID),
		Title:           c.Title,
		Position:        c.Position,
		CreatedAt:       c.CreatedAt.Time,
		UpdatedAt:       c.UpdatedAt.Time,
	}
}

// toChapterModels converts a slice of sqlc Chapters into domain Chapters.
func toChapterModels(rows []sqlc.Chapter) []*models.Chapter {
	chapters := make([]*models.Chapter, 0, len(rows))
	for _, row := range rows {
		chapters = append(chapters, toChapterModel(row))
	}
	return chapters
}

func (r *chapterRepo) Create(ctx context.Context, chapter *models.Chapter) (*models.Chapter, error) {
	providerID, err := toPgUUID(chapter.ProviderID)
	if err != nil {
		return nil, err
	}
	courseID, err := toPgUUID(chapter.CourseID)
	if err != nil {
		return nil, err
	}
	parentID, err := toPgUUIDPtr(chapter.ParentChapterID)
	if err != nil {
		return nil, err
	}

	row, err := r.q.CreateChapter(ctx, sqlc.CreateChapterParams{
		ID:              pgtype.UUID{Bytes: uuid.New(), Valid: true},
		ProviderID:      providerID,
		CourseID:        courseID,
		ParentChapterID: parentID,
		Title:           chapter.Title,
		Position:        chapter.Position,
	})
	if err != nil {
		return nil, err
	}

	return toChapterModel(row), nil
}

func (r *chapterRepo) GetByID(ctx context.Context, id, providerID string) (*models.Chapter, error) {
	chapterID, err := toPgUUID(id)
	if err != nil {
		return nil, err
	}
	provID, err := toPgUUID(providerID)
	if err != nil {
		return nil, err
	}

	row, err := r.q.GetChapter(ctx, sqlc.GetChapterParams{
		ID:         chapterID,
		ProviderID: provID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	return toChapterModel(row), nil
}

// ListByCourse retir
func (r *chapterRepo) ListByCourse(ctx context.Context, courseID, providerID string) ([]*models.Chapter, error) {
	crsID, err := toPgUUID(courseID)
	if err != nil {
		return nil, err
	}
	provID, err := toPgUUID(providerID)
	if err != nil {
		return nil, err
	}

	rows, err := r.q.ListChaptersByCourse(ctx, sqlc.ListChaptersByCourseParams{
		CourseID:   crsID,
		ProviderID: provID,
	})
	if err != nil {
		return nil, err
	}

	return toChapterModels(rows), nil
}

func (r *chapterRepo) Update(ctx context.Context, chapter *models.Chapter) (*models.Chapter, error) {
	chapterID, err := toPgUUID(chapter.ID)
	if err != nil {
		return nil, err
	}
	provID, err := toPgUUID(chapter.ProviderID)
	if err != nil {
		return nil, err
	}
	parentID, err := toPgUUIDPtr(chapter.ParentChapterID)
	if err != nil {
		return nil, err
	}

	row, err := r.q.UpdateChapter(ctx, sqlc.UpdateChapterParams{
		Title:           chapter.Title,
		Position:        chapter.Position,
		ParentChapterID: parentID,
		ID:              chapterID,
		ProviderID:      provID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	return toChapterModel(row), nil
}

func (r *chapterRepo) Delete(ctx context.Context, id, providerID string) error {
	chapterID, err := toPgUUID(id)
	if err != nil {
		return err
	}
	provID, err := toPgUUID(providerID)
	if err != nil {
		return err
	}

	return r.q.DeleteChapter(ctx, sqlc.DeleteChapterParams{
		ID:         chapterID,
		ProviderID: provID,
	})
}
