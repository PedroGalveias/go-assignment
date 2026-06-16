package service

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"course-service/internal/db/models"
	"course-service/internal/db/repos"
)

type courseRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}

func (req courseRequest) validate() error {
	if strings.TrimSpace(req.Title) == "" {
		return errors.New("title is required")
	}
	return nil
}

type courseResponse struct {
	ID          string    `json:"id"`
	ProviderID  string    `json:"provider_id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func toCourseResponse(c *models.Course) courseResponse {
	return courseResponse{
		ID:          c.ID,
		ProviderID:  c.ProviderID,
		Title:       c.Title,
		Description: c.Description,
		CreatedAt:   c.CreatedAt,
		UpdatedAt:   c.UpdatedAt,
	}
}

func (s *Server) createCourse(w http.ResponseWriter, r *http.Request) {
	providerID, ok := requireProviderID(w, r)
	if !ok {
		return
	}

	var req courseRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	if err := req.validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	var created *models.Course
	err := s.tx.RunAsProvider(r.Context(), providerID, func(rc *repos.Container) error {
		course, err := rc.Course.Create(r.Context(), &models.Course{
			ProviderID:  providerID,
			Title:       req.Title,
			Description: req.Description,
		})
		if err != nil {
			return err
		}
		created = course
		return nil
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create course")
		return
	}

	writeJSON(w, http.StatusCreated, toCourseResponse(created))
}

func (s *Server) getCourse(w http.ResponseWriter, r *http.Request) {
	providerID, ok := requireProviderID(w, r)
	if !ok {
		return
	}

	courseID, ok := parseUUIDParam(w, r, "courseID")
	if !ok {
		return
	}

	var course *models.Course
	err := s.tx.RunAsProvider(r.Context(), providerID, func(rc *repos.Container) error {
		c, err := rc.Course.GetByID(r.Context(), courseID, providerID)
		if err != nil {
			return err
		}
		course = c
		return nil
	})
	if err != nil {
		if errors.Is(err, repos.ErrNotFound) {
			writeError(w, http.StatusNotFound, "course not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to get course")
		return
	}

	writeJSON(w, http.StatusOK, toCourseResponse(course))
}

func (s *Server) listCourses(w http.ResponseWriter, r *http.Request) {
	providerID, ok := requireProviderID(w, r)
	if !ok {
		return
	}

	var courses []*models.Course
	err := s.tx.RunAsProvider(r.Context(), providerID, func(rc *repos.Container) error {
		list, err := rc.Course.List(r.Context(), providerID)
		if err != nil {
			return err
		}
		courses = list
		return nil
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list courses")
		return
	}

	responses := make([]courseResponse, 0, len(courses))
	for _, c := range courses {
		responses = append(responses, toCourseResponse(c))
	}
	writeJSON(w, http.StatusOK, responses)
}

func (s *Server) updateCourse(w http.ResponseWriter, r *http.Request) {
	providerID, ok := requireProviderID(w, r)
	if !ok {
		return
	}

	courseID, ok := parseUUIDParam(w, r, "courseID")
	if !ok {
		return
	}

	var req courseRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	if err := req.validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	var updated *models.Course
	err := s.tx.RunAsProvider(r.Context(), providerID, func(rc *repos.Container) error {
		c, err := rc.Course.Update(r.Context(), &models.Course{
			ID:          courseID,
			ProviderID:  providerID,
			Title:       req.Title,
			Description: req.Description,
		})
		if err != nil {
			return err
		}
		updated = c
		return nil
	})
	if err != nil {
		if errors.Is(err, repos.ErrNotFound) {
			writeError(w, http.StatusNotFound, "course not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to update course")
		return
	}

	writeJSON(w, http.StatusOK, toCourseResponse(updated))
}

func (s *Server) deleteCourse(w http.ResponseWriter, r *http.Request) {
	providerID, ok := requireProviderID(w, r)
	if !ok {
		return
	}

	courseID, ok := parseUUIDParam(w, r, "courseID")
	if !ok {
		return
	}

	err := s.tx.RunAsProvider(r.Context(), providerID, func(rc *repos.Container) error {
		return rc.Course.Delete(r.Context(), courseID, providerID)
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to delete course")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
