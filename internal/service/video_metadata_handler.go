package service

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"course-service/internal/db/models"
	"course-service/internal/db/repos"
)

type videoRequest struct {
	Title        string  `json:"title"`
	Description  *string `json:"description"`
	FileID       string  `json:"file_id"`
	SubtitleText *string `json:"subtitle_text"`
}

func (req videoRequest) validate() error {
	if strings.TrimSpace(req.Title) == "" {
		return errors.New("title is required")
	}
	if strings.TrimSpace(req.FileID) == "" {
		return errors.New("file_id is required")
	}
	return nil
}

type videoResponse struct {
	ID           string    `json:"id"`
	ProviderID   string    `json:"provider_id"`
	LessonID     string    `json:"lesson_id"`
	Title        string    `json:"title"`
	Description  *string   `json:"description"`
	FileID       string    `json:"file_id"`
	SubtitleText *string   `json:"subtitle_text"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func toVideoResponse(v *models.VideoMetadata) videoResponse {
	return videoResponse{
		ID:           v.ID,
		ProviderID:   v.ProviderID,
		LessonID:     v.LessonID,
		Title:        v.Title,
		Description:  v.Description,
		FileID:       v.FileID,
		SubtitleText: v.SubtitleText,
		CreatedAt:    v.CreatedAt,
		UpdatedAt:    v.UpdatedAt,
	}
}

func (s *Server) createVideo(w http.ResponseWriter, r *http.Request) {
	providerID, ok := requireProviderID(w, r)
	if !ok {
		return
	}

	lessonID, ok := parseUUIDParam(w, r, "lessonID")
	if !ok {
		return
	}

	var req videoRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	if err := req.validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	var created *models.VideoMetadata
	err := s.tx.RunAsProvider(r.Context(), providerID, func(rc *repos.Container) error {
		// Ensure the parent lesson exists and belongs to this provider.
		if _, err := rc.Lesson.GetByID(r.Context(), lessonID, providerID); err != nil {
			return err
		}
		video, err := rc.VideoMetadata.Create(r.Context(), &models.VideoMetadata{
			ProviderID:   providerID,
			LessonID:     lessonID,
			Title:        req.Title,
			Description:  req.Description,
			FileID:       req.FileID,
			SubtitleText: req.SubtitleText,
		})
		if err != nil {
			return err
		}
		created = video
		return nil
	})
	if err != nil {
		if errors.Is(err, repos.ErrNotFound) {
			writeError(w, http.StatusNotFound, "lesson not found")
			return
		}
		if errors.Is(err, repos.ErrVideoAlreadyExists) {
			writeError(w, http.StatusConflict, "lesson already has a video")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to create video")
		return
	}

	writeJSON(w, http.StatusCreated, toVideoResponse(created))
}

// respondVideo runs a video lookup under the provider's RLS context and writes
// the result. The caller supplies the specific lookup (by id, by lesson, ...).
func (s *Server) respondVideo(
	w http.ResponseWriter,
	r *http.Request,
	providerID string,
	lookup func(rc *repos.Container) (*models.VideoMetadata, error),
) {
	var video *models.VideoMetadata
	err := s.tx.RunAsProvider(r.Context(), providerID, func(rc *repos.Container) error {
		v, err := lookup(rc)
		if err != nil {
			return err
		}
		video = v
		return nil
	})
	if err != nil {
		if errors.Is(err, repos.ErrNotFound) {
			writeError(w, http.StatusNotFound, "video not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to get video")
		return
	}

	writeJSON(w, http.StatusOK, toVideoResponse(video))
}

func (s *Server) getVideo(w http.ResponseWriter, r *http.Request) {
	providerID, ok := requireProviderID(w, r)
	if !ok {
		return
	}

	videoID, ok := parseUUIDParam(w, r, "videoID")
	if !ok {
		return
	}

	s.respondVideo(w, r, providerID, func(rc *repos.Container) (*models.VideoMetadata, error) {
		return rc.VideoMetadata.GetByID(r.Context(), videoID, providerID)
	})
}

func (s *Server) getVideoByLesson(w http.ResponseWriter, r *http.Request) {
	providerID, ok := requireProviderID(w, r)
	if !ok {
		return
	}

	lessonID, ok := parseUUIDParam(w, r, "lessonID")
	if !ok {
		return
	}

	s.respondVideo(w, r, providerID, func(rc *repos.Container) (*models.VideoMetadata, error) {
		return rc.VideoMetadata.GetByLesson(r.Context(), lessonID, providerID)
	})
}

func (s *Server) updateVideo(w http.ResponseWriter, r *http.Request) {
	providerID, ok := requireProviderID(w, r)
	if !ok {
		return
	}

	videoID, ok := parseUUIDParam(w, r, "videoID")
	if !ok {
		return
	}

	var req videoRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	if err := req.validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	var updated *models.VideoMetadata
	err := s.tx.RunAsProvider(r.Context(), providerID, func(rc *repos.Container) error {
		v, err := rc.VideoMetadata.Update(r.Context(), &models.VideoMetadata{
			ID:           videoID,
			ProviderID:   providerID,
			Title:        req.Title,
			Description:  req.Description,
			FileID:       req.FileID,
			SubtitleText: req.SubtitleText,
		})
		if err != nil {
			return err
		}
		updated = v
		return nil
	})
	if err != nil {
		if errors.Is(err, repos.ErrNotFound) {
			writeError(w, http.StatusNotFound, "video not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to update video")
		return
	}

	writeJSON(w, http.StatusOK, toVideoResponse(updated))
}

func (s *Server) deleteVideo(w http.ResponseWriter, r *http.Request) {
	providerID, ok := requireProviderID(w, r)
	if !ok {
		return
	}

	videoID, ok := parseUUIDParam(w, r, "videoID")
	if !ok {
		return
	}

	err := s.tx.RunAsProvider(r.Context(), providerID, func(rc *repos.Container) error {
		return rc.VideoMetadata.Delete(r.Context(), videoID, providerID)
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to delete video")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
