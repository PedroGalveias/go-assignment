package service

import (
	"course-service/internal/db/models"
	"course-service/internal/db/repos"
	"errors"
	"net/http"
	"strings"
	"time"
)

type lessonRequest struct {
	Title    string `json:"title"`
	Position int32  `json:"position"`
}

type lessonResponse struct {
	ID         string    `json:"id"`
	ProviderID string    `json:"provider_id"`
	ChapterID  string    `json:"chapter_id"`
	Title      string    `json:"title"`
	Position   int32     `json:"position"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func (req lessonRequest) validate() error {
	if strings.TrimSpace(req.Title) == "" {
		return errors.New("title is required")
	}

	return nil
}

func toLessonResponse(l *models.Lesson) lessonResponse {
	return lessonResponse{
		ID:         l.ID,
		ProviderID: l.ProviderID,
		ChapterID:  l.ChapterID,
		Title:      l.Title,
		Position:   l.Position,
		CreatedAt:  l.CreatedAt,
		UpdatedAt:  l.UpdatedAt,
	}
}

func (s *Server) createLesson(w http.ResponseWriter, r *http.Request) {
	providerID, ok := requireProviderID(w, r)
	if !ok {
		return
	}

	chapterID, ok := parseUUIDParam(w, r, "chapterID")
	if !ok {
		return
	}

	var req lessonRequest
	if !decodeJSON(w, r, &req) {
		return
	}

	if err := req.validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	var created *models.Lesson
	err := s.tx.RunAsProvider(r.Context(), providerID, func(rc *repos.Container) error {
		// Ensure the parent chapter exists and belongs to this provider.
		if _, err := rc.Chapter.GetByID(r.Context(), chapterID, providerID); err != nil {
			return err
		}
		lesson, err := rc.Lesson.Create(r.Context(), &models.Lesson{
			ProviderID: providerID,
			ChapterID:  chapterID,
			Title:      req.Title,
			Position:   req.Position,
		})
		if err != nil {
			return err
		}
		created = lesson
		return nil
	})

	if err != nil {
		if errors.Is(err, repos.ErrNotFound) {
			writeError(w, http.StatusNotFound, "chapter not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to create lesson")
		return
	}

	writeJSON(w, http.StatusCreated, toLessonResponse(created))
}

func (s *Server) getLesson(w http.ResponseWriter, r *http.Request) {
	providerID, ok := requireProviderID(w, r)
	if !ok {
		return
	}

	lessonID, ok := parseUUIDParam(w, r, "lessonID")
	if !ok {
		return
	}

	var lesson *models.Lesson
	err := s.tx.RunAsProvider(r.Context(), providerID, func(rc *repos.Container) error {
		l, err := rc.Lesson.GetByID(r.Context(), lessonID, providerID)
		if err != nil {
			return err
		}
		lesson = l

		return nil
	})
	if err != nil {
		if errors.Is(err, repos.ErrNotFound) {
			writeError(w, http.StatusNotFound, "lesson not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to get lesson")
		return
	}

	writeJSON(w, http.StatusOK, toLessonResponse(lesson))
}

func (s *Server) listLessonsByChapter(w http.ResponseWriter, r *http.Request) {
	providerID, ok := requireProviderID(w, r)
	if !ok {
		return
	}

	chapterID, ok := parseUUIDParam(w, r, "chapterID")
	if !ok {
		return
	}

	var lessons []*models.Lesson
	err := s.tx.RunAsProvider(r.Context(), providerID, func(rc *repos.Container) error {
		list, err := rc.Lesson.ListByChapter(r.Context(), chapterID, providerID)
		if err != nil {
			return err
		}
		lessons = list
		return nil
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list lessons")
		return
	}

	responses := make([]lessonResponse, 0, len(lessons))
	for _, l := range lessons {
		responses = append(responses, toLessonResponse(l))
	}
	writeJSON(w, http.StatusOK, responses)
}

func (s *Server) updateLesson(w http.ResponseWriter, r *http.Request) {
	providerID, ok := requireProviderID(w, r)
	if !ok {
		return
	}

	lessonID, ok := parseUUIDParam(w, r, "lessonID")
	if !ok {
		return
	}

	var req lessonRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	if err := req.validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	var updated *models.Lesson

	err := s.tx.RunAsProvider(r.Context(), providerID, func(rc *repos.Container) error {
		l, err := rc.Lesson.Update(r.Context(), &models.Lesson{
			ID:         lessonID,
			ProviderID: providerID,
			Title:      req.Title,
			Position:   req.Position,
		})

		if err != nil {
			return err
		}

		updated = l
		return nil
	})

	if err != nil {
		if errors.Is(err, repos.ErrNotFound) {
			writeError(w, http.StatusNotFound, "lesson not found")
			return
		}

		writeError(w, http.StatusInternalServerError, "failed to update lesson")
		return
	}

	writeJSON(w, http.StatusOK, toLessonResponse(updated))
}

func (s *Server) deleteLesson(w http.ResponseWriter, r *http.Request) {
	providerID, ok := requireProviderID(w, r)
	if !ok {
		return
	}

	lessonID, ok := parseUUIDParam(w, r, "lessonID")
	if !ok {
		return
	}

	err := s.tx.RunAsProvider(r.Context(), providerID, func(rc *repos.Container) error {
		return rc.Lesson.Delete(r.Context(), lessonID, providerID)
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to delete lesson")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
