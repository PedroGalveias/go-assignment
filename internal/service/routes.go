package service

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func (s *Server) registerRoutes() {
	s.router.Use(middleware.RequestID)
	s.router.Use(middleware.Logger)
	s.router.Use(middleware.Recoverer)

	// Health check — no provider context required.
	s.router.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	// All resource routes require a valid provider context.
	s.router.Group(func(r chi.Router) {
		r.Use(ProviderContext)

		r.Route("/courses", func(r chi.Router) {
			r.Post("/", s.createCourse)
			r.Get("/", s.listCourses)
			r.Get("/{courseID}", s.getCourse)
			r.Put("/{courseID}", s.updateCourse)
			r.Delete("/{courseID}", s.deleteCourse)
			r.Post("/{courseID}/chapters", s.createChapter)
			r.Get("/{courseID}/chapters", s.listChaptersByCourse)
		})

		r.Route("/chapters", func(r chi.Router) {
			r.Get("/{chapterID}", s.getChapter)
			r.Put("/{chapterID}", s.updateChapter)
			r.Delete("/{chapterID}", s.deleteChapter)
			r.Post("/{chapterID}/lessons", s.createLesson)
			r.Get("/{chapterID}/lessons", s.listLessonsByChapter)
		})

		r.Route("/lessons", func(r chi.Router) {
			r.Get("/{lessonID}", s.getLesson)
			r.Put("/{lessonID}", s.updateLesson)
			r.Delete("/{lessonID}", s.deleteLesson)
			r.Post("/{lessonID}/video", s.createVideo)
			r.Get("/{lessonID}/video", s.getVideoByLesson)
		})

		r.Route("/videos", func(r chi.Router) {
			r.Get("/{videoID}", s.getVideo)
			r.Put("/{videoID}", s.updateVideo)
			r.Delete("/{videoID}", s.deleteVideo)
		})
	})
}
