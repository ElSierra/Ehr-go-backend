package handlers

import (
	"backend/internal/store"
	"log"

	"github.com/go-playground/validator/v10"
)
type DBTX interface {
	store.DBTX
}

type Service struct {
	Repo     *store.Queries
	ConnPool store.DBTX
}

type Handler struct {
	Logger   *log.Logger
	Validate *validator.Validate
	Service *Service
}

func NewHandler(log *log.Logger, validate *validator.Validate, Service *Service) *Handler {
	return &Handler{
		Logger:   log,
		Validate: validate,
		Service: Service,
	}
}
