package cmd

import (
	"boilerplate/config"
	"boilerplate/example"
	"boilerplate/infra/db"
	"boilerplate/repo"
	"boilerplate/rest"
	exampleHandler "boilerplate/rest/handlers/example"
	middleware "boilerplate/rest/middlewares"
	"fmt"
	"os"
)

func Serve() {
	cnf := config.GetConfig()

	dbCon, err := db.NewConnection(cnf.DB)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	err = db.MigrateDB(dbCon, "./migrations")
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	// ── Repos ──────────────────────────────────────────────────────────────
	exampleRepo := repo.NewExampleRepo(dbCon)

	// ── Services ───────────────────────────────────────────────────────────
	exampleSvc := example.NewService(exampleRepo)

	// ── Handlers ───────────────────────────────────────────────────────────
	middlewares := middleware.NewMiddlewares(cnf)
	exHandler := exampleHandler.NewHandler(middlewares, exampleSvc)

	// ── Server ─────────────────────────────────────────────────────────────
	server := rest.NewServer(cnf, exHandler)
	server.Start()
}
