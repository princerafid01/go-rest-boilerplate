package rest

import (
	"boilerplate/config"
	exampleHandler "boilerplate/rest/handlers/example"
	middleware "boilerplate/rest/middlewares"
	"fmt"
	"net/http"
	"os"
	"strconv"
)

type Server struct {
	cnf            *config.Config
	exampleHandler *exampleHandler.Handler
	// Add more handlers here as the project grows
}

func NewServer(cnf *config.Config, exHandler *exampleHandler.Handler) *Server {
	return &Server{
		cnf:            cnf,
		exampleHandler: exHandler,
	}
}

func (s *Server) Start() {
	manager := middleware.NewManger()
	manager.Use(middleware.Preflight, middleware.Cors, middleware.Logger)

	mux := http.NewServeMux()
	wrappedMux := manager.WrapMux(mux)

	// Register feature routes
	s.exampleHandler.RegisterRoutes(mux, manager)

	addr := ":" + strconv.Itoa(s.cnf.HttpPort)
	fmt.Println("Server running on", addr)
	if err := http.ListenAndServe(addr, wrappedMux); err != nil {
		fmt.Println("Error starting server:", err)
		os.Exit(1)
	}
}
