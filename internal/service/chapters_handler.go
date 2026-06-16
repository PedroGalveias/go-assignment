package service

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"

	"course-service/internal/db/models"
	"course-service/internal/db/repos"
)

type chapterRequest struct {
	Title           string  `json:"title"`
	Position        int32   `json:"position"`
	ParentChapterID *string `json:"parent_chapter_id"`
}

func (req chapterRequest) validate() error {
	if strings.TrimSpace(req.Title) == "" {
		return errors.New("title is required")
	}
	if req.ParentChapterID != nil {
		if _, err := uuid.Parse(*req.ParentChapterID); err != nil {
			return errors.New("parent_chapter_id must be a UUID")
		}
	}
	return nil
}

type chapterResponse struct {
	ID              string    `json:"id"`
	ProviderID      string    `json:"provider_id"`
	CourseID        string    `json:"course_id"`
	ParentChapterID *string   `json:"parent_chapter_id"`
	Title           string    `json:"title"`
	Position        int32     `json:"position"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

func toChapterResponse(c *models.Chapter) chapterResponse {
	return chapterResponse{
		ID:              c.ID,
		ProviderID:      c.ProviderID,
		CourseID:        c.CourseID,
		ParentChapterID: c.ParentChapterID,
		Title:           c.Title,
		Position:        c.Position,
		CreatedAt:       c.CreatedAt,
		UpdatedAt:       c.UpdatedAt,
	}
}

func (s *Server) createChapter(w http.ResponseWriter, r *http.Request) {
	providerID, ok := requireProviderID(w, r)
	if !ok {
		return
	}

	courseID, ok := parseUUIDParam(w, r, "courseID")
	if !ok {
		return
	}

	var req chapterRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	if err := req.validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	var created *models.Chapter
	err := s.tx.RunAsProvider(r.Context(), providerID, func(rc *repos.Container) error {
		// Ensure the parent course exists and belongs to this provider.
		if _, err := rc.Course.GetByID(r.Context(), courseID, providerID); err != nil {
			return err
		}
		chapter, err := rc.Chapter.Create(r.Context(), &models.Chapter{
			ProviderID:      providerID,
			CourseID:        courseID,
			ParentChapterID: req.ParentChapterID,
			Title:           req.Title,
			Position:        req.Position,
		})
		if err != nil {
			return err
		}
		created = chapter
		return nil
	})
	if err != nil {
		if errors.Is(err, repos.ErrNotFound) {
			writeError(w, http.StatusNotFound, "course not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to create chapter")
		return
	}

	writeJSON(w, http.StatusCreated, toChapterResponse(created))
}

func (s *Server) getChapter(w http.ResponseWriter, r *http.Request) {
	providerID, ok := requireProviderID(w, r)
	if !ok {
		return
	}

	chapterID, ok := parseUUIDParam(w, r, "chapterID")
	if !ok {
		return
	}

	var chapter *models.Chapter
	err := s.tx.RunAsProvider(r.Context(), providerID, func(rc *repos.Container) error {
		c, err := rc.Chapter.GetByID(r.Context(), chapterID, providerID)
		if err != nil {
			return err
		}
		chapter = c
		return nil
	})
	if err != nil {
		if errors.Is(err, repos.ErrNotFound) {
			writeError(w, http.StatusNotFound, "chapter not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to get chapter")
		return
	}

	writeJSON(w, http.StatusOK, toChapterResponse(chapter))
}

func (s *Server) listChaptersByCourse(w http.ResponseWriter, r *http.Request) {
	providerID, ok := requireProviderID(w, r)
	if !ok {
		return
	}

	courseID, ok := parseUUIDParam(w, r, "courseID")
	if !ok {
		return
	}

	var chapters []*models.Chapter
	err := s.tx.RunAsProvider(r.Context(), providerID, func(rc *repos.Container) error {
		list, err := rc.Chapter.ListByCourse(r.Context(), courseID, providerID)
		if err != nil {
			return err
		}
		chapters = list
		return nil
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list chapters")
		return
	}

	responses := make([]chapterResponse, 0, len(chapters))
	for _, c := range chapters {
		responses = append(responses, toChapterResponse(c))
	}
	writeJSON(w, http.StatusOK, responses)
}

func (s *Server) updateChapter(w http.ResponseWriter, r *http.Request) {
	providerID, ok := requireProviderID(w, r)
	if !ok {
		return
	}

	chapterID, ok := parseUUIDParam(w, r, "chapterID")
	if !ok {
		return
	}

	var req chapterRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	if err := req.validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	var updated *models.Chapter
	err := s.tx.RunAsProvider(r.Context(), providerID, func(rc *repos.Container) error {
		c, err := rc.Chapter.Update(r.Context(), &models.Chapter{
			ID:              chapterID,
			ProviderID:      providerID,
			ParentChapterID: req.ParentChapterID,
			Title:           req.Title,
			Position:        req.Position,
		})
		if err != nil {
			return err
		}
		updated = c
		return nil
	})
	if err != nil {
		if errors.Is(err, repos.ErrNotFound) {
			writeError(w, http.StatusNotFound, "chapter not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to update chapter")
		return
	}

	writeJSON(w, http.StatusOK, toChapterResponse(updated))
}

func (s *Server) deleteChapter(w http.ResponseWriter, r *http.Request) {
	providerID, ok := requireProviderID(w, r)
	if !ok {
		return
	}

	chapterID, ok := parseUUIDParam(w, r, "chapterID")
	if !ok {
		return
	}

	err := s.tx.RunAsProvider(r.Context(), providerID, func(rc *repos.Container) error {
		return rc.Chapter.Delete(r.Context(), chapterID, providerID)
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to delete chapter")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
