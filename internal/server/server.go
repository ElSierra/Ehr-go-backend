package server

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/go-playground/validator/v10"
	_ "github.com/joho/godotenv/autoload"

	"backend/internal/config"
	"backend/internal/database"
	"backend/internal/handlers"
	"backend/internal/middleware"
	"backend/internal/store"
)

type Server struct {
	port           int
	db             database.Service
	AuthHandler    handlers.Handler
	AuthMiddleware middleware.AuthMiddleware
	PatientHandler handlers.Handler
}

func NewServer() *http.Server {
	port := config.Load().PORT
	portInt, err := strconv.Atoi(port)
	//Initializing the database
	db := database.New()
	// Getting Queries from Sqlc
	repo := store.New(db.GetDB())
	//Initializing Logger
	logger := log.New(os.Stdout, "⚡ ", log.Default().Flags())
	//Initializing Validator for input params
	validate := validator.New(validator.WithRequiredStructEnabled())

	if err != nil {
		log.Fatal("port not found")
	}
	//Creating handler for auth
	authHandler := handlers.NewHandler(logger, validate, &handlers.Service{
		Repo:     repo,
		ConnPool: db.GetDB(),
	})
	patientHandler := handlers.NewHandler(logger, validate, &handlers.Service{
		Repo:     repo,
		ConnPool: db.GetDB(),
	})
	NewServer := &Server{
		port:           portInt,
		db:             database.New(),
		AuthHandler:    *authHandler,
		PatientHandler: *patientHandler,
		AuthMiddleware: middleware.AuthMiddleware{
			User: middleware.Anon.User,
		},
	}

	// Declare Server config
	server := &http.Server{
		Addr:         fmt.Sprintf(":%d", NewServer.port),
		Handler:      NewServer.RegisterRoutes(),
		IdleTimeout:  time.Minute,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
	}

	return server
}
