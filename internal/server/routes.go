package server

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)

func (s *Server) RegisterRoutes() http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.Logger)

	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"https://*", "http://*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS", "PATCH"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	r.Post("/auth/register", s.AuthHandler.RegisterUser)

	r.Post("/auth/login", s.AuthHandler.LoginUser)
	r.Group(func(r chi.Router) {
		r.Use(s.AuthMiddleware.Authenticate)
		r.Use(s.AuthMiddleware.RequireAuth)
		r.Get("/auth/me", s.AuthHandler.GetMe)
		r.Get("/audit-logs",s.AuthHandler.GetAuditLog)
		r.Post("/patients", s.AuthMiddleware.RequirePermission("patients:create")(s.PatientHandler.CreatePatient))
		r.Get("/patients", s.AuthMiddleware.RequirePermission("patients:view")(s.PatientHandler.GetAllPatients))
		r.Get("/patients/{id}", s.AuthMiddleware.RequirePermission("patients:view")(s.PatientHandler.GetSinglePatient))
		r.Post("/encounters", s.AuthMiddleware.RequirePermission("encounters:create")(s.PatientHandler.CreateEncounter))
		r.Post("/prescriptions", s.AuthMiddleware.RequirePermission("prescription:create")(s.PatientHandler.CreatePrescription))
		r.Get("/patients/{id}/records", s.AuthMiddleware.RequirePermission("patients:view")(s.PatientHandler.GetEncounterPrescriptions))

	})
	r.Get("/health", s.healthHandler)

	return r
}

func (s *Server) healthHandler(w http.ResponseWriter, r *http.Request) {
	jsonResp, _ := json.Marshal(s.db.Health())
	_, _ = w.Write(jsonResp)
}
