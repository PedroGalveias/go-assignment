package integration

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"course-service/internal/db/models"
	"course-service/internal/db/repos"
	"course-service/internal/service"
)

func TestProviderCannotAccessOtherProvidersData(t *testing.T) {
	pool, tx := setupTestDB(t)
	ctx := context.Background()

	providerA := seedProvider(t, pool, "Provider A")
	providerB := seedProvider(t, pool, "Provider B")

	// Provider A creates a course.
	var courseA *models.Course
	err := tx.RunAsProvider(ctx, providerA, func(rc *repos.Container) error {
		c, err := rc.Course.Create(ctx, &models.Course{
			ProviderID:  providerA,
			Title:       "A's private course",
			Description: "secret",
		})
		courseA = c
		return err
	})
	require.NoError(t, err)

	// Provider B lists courses. Should not see A's course.
	err = tx.RunAsProvider(ctx, providerB, func(rc *repos.Container) error {
		list, err := rc.Course.List(ctx, providerB)
		require.NoError(t, err)
		assert.Empty(t, list)
		return nil
	})
	require.NoError(t, err)

	// Provider B fetching A's course by id. Should be ErrNotFound.
	err = tx.RunAsProvider(ctx, providerB, func(rc *repos.Container) error {
		_, err := rc.Course.GetByID(ctx, courseA.ID, providerB)
		assert.ErrorIs(t, err, repos.ErrNotFound)
		return nil
	})
	require.NoError(t, err)

	// RLS proof, independent of the repo's explicit WHERE clause:
	// as provider B, a RAW unfiltered SELECT returns zero rows.
	txB, err := pool.Begin(ctx)
	require.NoError(t, err)
	defer txB.Rollback(ctx)

	_, err = txB.Exec(ctx, "SELECT set_config('app.current_provider_id', $1, true)", providerB)
	require.NoError(t, err)

	var count int
	err = txB.QueryRow(ctx, "SELECT count(*) FROM courses").Scan(&count)
	require.NoError(t, err)
	assert.Equal(t, 0, count, "RLS must hide A's course from B even without a WHERE clause")
}

func TestCreateNestedHierarchy(t *testing.T) {
	pool, tx := setupTestDB(t)
	ctx := context.Background()
	provider := seedProvider(t, pool, "Provider")

	var parent, sub *models.Chapter
	var video *models.VideoMetadata

	err := tx.RunAsProvider(ctx, provider, func(rc *repos.Container) error {
		course, err := rc.Course.Create(ctx, &models.Course{
			ProviderID: provider, Title: "Go Basics", Description: "intro",
		})
		if err != nil {
			return err
		}

		parent, err = rc.Chapter.Create(ctx, &models.Chapter{
			ProviderID: provider, CourseID: course.ID, Title: "Introduction",
		})
		if err != nil {
			return err
		}

		sub, err = rc.Chapter.Create(ctx, &models.Chapter{
			ProviderID: provider, CourseID: course.ID,
			ParentChapterID: &parent.ID, Title: "Sub-chapter",
		})
		if err != nil {
			return err
		}

		lesson, err := rc.Lesson.Create(ctx, &models.Lesson{
			ProviderID: provider, ChapterID: sub.ID, Title: "Lesson 1",
		})
		if err != nil {
			return err
		}

		subtitle := "hallo welt"
		video, err = rc.VideoMetadata.Create(ctx, &models.VideoMetadata{
			ProviderID: provider, LessonID: lesson.ID,
			Title: "Intro video", FileID: "file-123", SubtitleText: &subtitle,
		})
		return err
	})
	require.NoError(t, err)

	// Nesting: parent is top-level, sub points at parent.
	assert.Nil(t, parent.ParentChapterID)
	require.NotNil(t, sub.ParentChapterID)
	assert.Equal(t, parent.ID, *sub.ParentChapterID)

	// Subtitle
	require.NotNil(t, video.SubtitleText)
	assert.Equal(t, "hallo welt", *video.SubtitleText)
}

func TestOneVideoPerLessonIsEnforced(t *testing.T) {
	pool, tx := setupTestDB(t)
	ctx := context.Background()
	provider := seedProvider(t, pool, "Provider")

	// Set up a lesson that already has one video.
	var lessonID string
	err := tx.RunAsProvider(ctx, provider, func(rc *repos.Container) error {
		course, err := rc.Course.Create(ctx, &models.Course{
			ProviderID: provider, Title: "Go Basics", Description: "intro",
		})
		if err != nil {
			return err
		}
		chapter, err := rc.Chapter.Create(ctx, &models.Chapter{
			ProviderID: provider, CourseID: course.ID, Title: "Introduction",
		})
		if err != nil {
			return err
		}
		lesson, err := rc.Lesson.Create(ctx, &models.Lesson{
			ProviderID: provider, ChapterID: chapter.ID, Title: "Lesson 1",
		})
		if err != nil {
			return err
		}
		lessonID = lesson.ID

		_, err = rc.VideoMetadata.Create(ctx, &models.VideoMetadata{
			ProviderID: provider, LessonID: lesson.ID, Title: "First video", FileID: "file-1",
		})
		return err
	})
	require.NoError(t, err)

	// A second video for the same lesson must be rejected.
	err = tx.RunAsProvider(ctx, provider, func(rc *repos.Container) error {
		_, err := rc.VideoMetadata.Create(ctx, &models.VideoMetadata{
			ProviderID: provider, LessonID: lessonID, Title: "Second video", FileID: "file-2",
		})
		return err
	})
	assert.ErrorIs(t, err, repos.ErrVideoAlreadyExists)
}

func TestRequestWithoutProviderHeaderIsRejected(t *testing.T) {
	_, tx := setupTestDB(t)
	srv := service.NewServer(tx)

	// No X-Provider-ID header → rejected by the ProviderContext middleware.
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/courses", nil))
	assert.Equal(t, http.StatusUnauthorized, rec.Code)
}

func TestInvalidRequestsReturnErrorResponses(t *testing.T) {
	pool, tx := setupTestDB(t)
	provider := seedProvider(t, pool, "Provider")
	srv := service.NewServer(tx)

	// Empty title → 400 (input validation).
	body := strings.NewReader(`{"title":"","description":"x"}`)
	req := httptest.NewRequest(http.MethodPost, "/courses", body)
	req.Header.Set("X-Provider-ID", provider)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	assert.Equal(t, http.StatusBadRequest, rec.Code)

	// Non-existent course → 404 (resource not found).
	req = httptest.NewRequest(http.MethodGet, "/courses/"+uuid.NewString(), nil)
	req.Header.Set("X-Provider-ID", provider)
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	assert.Equal(t, http.StatusNotFound, rec.Code)
}
