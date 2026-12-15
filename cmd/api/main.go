package main

import (
	"database/sql"
	"log/slog"
	"net/http"
	"os"

	"github.com/DrummDaddy/buildservice/internal/config"
	"github.com/DrummDaddy/buildservice/internal/handlers"
	"github.com/DrummDaddy/buildservice/internal/migrator"
	"github.com/DrummDaddy/buildservice/internal/repository"
	_ "modernc.org/sqlite"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("Failed to load config:", "error", err)
		os.Exit(1)
	}

	level := new(slog.LevelVar)
	level.Set(slog.LevelInfo)

	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: level,
	}))
	slog.SetDefault(logger)

	slog.Info("BuildService API starting...", "app_name", cfg.AppName)

	db, err := sql.Open("sqlite", cfg.DBPath)
	if err != nil {
		slog.Error("Failed to open database:", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		slog.Error("Failed to ping database:", "error", err)
		os.Exit(1)
	}

	dbURL := "sqlite://" + cfg.DBPath
	if err := migrator.Run(dbURL, "./migrations"); err != nil {
		slog.Error("Failed to run migrations:", "error", err)
		os.Exit(1)
	}

	slog.Info("Migrations applied successfully")

	repo := repository.NewProjectRepository(db)

	router := handlers.NewRouter(repo)

	slog.Info("Server starting", "port", cfg.AppPort)
	if err := http.ListenAndServe(cfg.AppPort, router); err != nil {
		slog.Error("Failed to start server:", "error", err)
		os.Exit(1)
	}
}
