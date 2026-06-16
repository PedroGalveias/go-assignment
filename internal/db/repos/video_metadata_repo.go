package repos

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"course-service/internal/db/models"
	"course-service/internal/sqlc"
)

type VideoMetadataRepo interface {
	Create(ctx context.Context, video *models.VideoMetadata) (*models.VideoMetadata, error)
	GetByID(ctx context.Context, id, providerID string) (*models.VideoMetadata, error)
	GetByLesson(ctx context.Context, lessonID, providerID string) (*models.VideoMetadata, error)
	Update(ctx context.Context, video *models.VideoMetadata) (*models.VideoMetadata, error)
	Delete(ctx context.Context, id, providerID string) error
}

type videoMetadataRepo struct {
	q *sqlc.Queries
}

func NewVideoMetadataRepo(q *sqlc.Queries) VideoMetadataRepo {
	return &videoMetadataRepo{q: q}
}

// toVideoMetadataModel converts a sqlc generated VideoMetadatum into a domain VideoMetadata.
func toVideoMetadataModel(v sqlc.VideoMetadatum) *models.VideoMetadata {
	return &models.VideoMetadata{
		ID:           fromPgUUID(v.ID),
		ProviderID:   fromPgUUID(v.ProviderID),
		LessonID:     fromPgUUID(v.LessonID),
		Title:        v.Title,
		Description:  fromPgText(v.Description),
		FileID:       v.FileID,
		SubtitleText: fromPgText(v.SubtitleText),
		CreatedAt:    v.CreatedAt.Time,
		UpdatedAt:    v.UpdatedAt.Time,
	}
}

func (r *videoMetadataRepo) Create(ctx context.Context, video *models.VideoMetadata) (*models.VideoMetadata, error) {
	providerID, err := toPgUUID(video.ProviderID)
	if err != nil {
		return nil, err
	}
	lessonID, err := toPgUUID(video.LessonID)
	if err != nil {
		return nil, err
	}

	row, err := r.q.CreateVideoMetadata(ctx, sqlc.CreateVideoMetadataParams{
		ID:           pgtype.UUID{Bytes: uuid.New(), Valid: true},
		ProviderID:   providerID,
		LessonID:     lessonID,
		Title:        video.Title,
		Description:  toPgText(video.Description),
		FileID:       video.FileID,
		SubtitleText: toPgText(video.SubtitleText),
	})
	if err != nil {
		var pgErr *pgconn.PgError
		// error 23505 -> unique_violation (https://www.postgresql.org/docs/current/errcodes-appendix.html)
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, ErrVideoAlreadyExists
		}

		return nil, err
	}

	return toVideoMetadataModel(row), nil
}

func (r *videoMetadataRepo) GetByID(ctx context.Context, id, providerID string) (*models.VideoMetadata, error) {
	videoID, err := toPgUUID(id)
	if err != nil {
		return nil, err
	}
	provID, err := toPgUUID(providerID)
	if err != nil {
		return nil, err
	}

	row, err := r.q.GetVideoMetadata(ctx, sqlc.GetVideoMetadataParams{
		ID:         videoID,
		ProviderID: provID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	return toVideoMetadataModel(row), nil
}

func (r *videoMetadataRepo) GetByLesson(ctx context.Context, lessonID, providerID string) (*models.VideoMetadata, error) {
	lessID, err := toPgUUID(lessonID)
	if err != nil {
		return nil, err
	}
	provID, err := toPgUUID(providerID)
	if err != nil {
		return nil, err
	}

	row, err := r.q.GetVideoMetadataByLesson(ctx, sqlc.GetVideoMetadataByLessonParams{
		LessonID:   lessID,
		ProviderID: provID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	return toVideoMetadataModel(row), nil
}

func (r *videoMetadataRepo) Update(ctx context.Context, video *models.VideoMetadata) (*models.VideoMetadata, error) {
	videoID, err := toPgUUID(video.ID)
	if err != nil {
		return nil, err
	}
	provID, err := toPgUUID(video.ProviderID)
	if err != nil {
		return nil, err
	}

	row, err := r.q.UpdateVideoMetadata(ctx, sqlc.UpdateVideoMetadataParams{
		Title:        video.Title,
		Description:  toPgText(video.Description),
		FileID:       video.FileID,
		SubtitleText: toPgText(video.SubtitleText),
		ID:           videoID,
		ProviderID:   provID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	return toVideoMetadataModel(row), nil
}

func (r *videoMetadataRepo) Delete(ctx context.Context, id, providerID string) error {
	videoID, err := toPgUUID(id)
	if err != nil {
		return err
	}
	provID, err := toPgUUID(providerID)
	if err != nil {
		return err
	}

	return r.q.DeleteVideoMetadata(ctx, sqlc.DeleteVideoMetadataParams{
		ID:         videoID,
		ProviderID: provID,
	})
}
