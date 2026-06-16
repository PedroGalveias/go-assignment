package repos

import (
	"context"
	"course-service/internal/db/models"
	"course-service/internal/sqlc"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type CourseRepo interface {
	Create(ctx context.Context, course *models.Course) (*models.Course, error)
	GetByID(ctx context.Context, id string, providerID string) (*models.Course, error)
	List(ctx context.Context, providerID string) ([]*models.Course, error)
	Update(ctx context.Context, course *models.Course) (*models.Course, error)
	Delete(ctx context.Context, id string, providerID string) error
}

type courseRepo struct {
	q *sqlc.Queries
}

func NewCourseRepo(q *sqlc.Queries) CourseRepo {
	return &courseRepo{q: q}
}

// toCourseModel converts a sqlc generated Course to a domain Course type
func toCourseModel(c sqlc.Course) *models.Course {
	return &models.Course{
		ID:          fromPgUUID(c.ID),
		ProviderID:  fromPgUUID(c.ProviderID),
		Title:       c.Title,
		Description: c.Description,
		CreatedAt:   c.CreatedAt.Time,
		UpdatedAt:   c.UpdatedAt.Time,
	}
}

func (r *courseRepo) Create(ctx context.Context, course *models.Course) (*models.Course, error) {
	providerID, err := toPgUUID(course.ProviderID)
	if err != nil {
		return nil, err
	}

	row, err := r.q.CreateCourse(ctx, sqlc.CreateCourseParams{
		ID:          pgtype.UUID{Bytes: uuid.New(), Valid: true},
		ProviderID:  providerID,
		Title:       course.Title,
		Description: course.Description,
	})
	if err != nil {
		return nil, err
	}

	return toCourseModel(row), nil

}

func (r *courseRepo) GetByID(ctx context.Context, id string, providerID string) (*models.Course, error) {
	courseID, err := toPgUUID(id)
	if err != nil {
		return nil, err
	}

	provID, err := toPgUUID(providerID)
	if err != nil {
		return nil, err
	}

	row, err := r.q.GetCourse(ctx, sqlc.GetCourseParams{
		ID:         courseID,
		ProviderID: provID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	return toCourseModel(row), nil
}

func (r *courseRepo) List(ctx context.Context, providerID string) ([]*models.Course, error) {
	provID, err := toPgUUID(providerID)
	if err != nil {
		return nil, err
	}

	rows, err := r.q.ListCourses(ctx, provID)
	if err != nil {
		return nil, err
	}

	courses := make([]*models.Course, 0, len(rows))
	for _, row := range rows {
		courses = append(courses, toCourseModel(row))
	}

	return courses, nil
}

func (r *courseRepo) Update(ctx context.Context, course *models.Course) (*models.Course, error) {
	courseID, err := toPgUUID(course.ID)
	if err != nil {
		return nil, err
	}

	provID, err := toPgUUID(course.ProviderID)
	if err != nil {
		return nil, err
	}

	row, err := r.q.UpdateCourse(ctx, sqlc.UpdateCourseParams{
		ID:          courseID,
		ProviderID:  provID,
		Title:       course.Title,
		Description: course.Description,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	return toCourseModel(row), nil
}

func (r *courseRepo) Delete(ctx context.Context, id string, providerID string) error {
	courseID, err := toPgUUID(id)
	if err != nil {
		return err
	}

	provID, err := toPgUUID(providerID)
	if err != nil {
		return err
	}

	return r.q.DeleteCourse(ctx, sqlc.DeleteCourseParams{
		ID:         courseID,
		ProviderID: provID,
	})
}
