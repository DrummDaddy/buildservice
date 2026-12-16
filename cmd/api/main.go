package main

import (
	"database/sql"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/DrummDaddy/buildservice/internal/config"
	"github.com/DrummDaddy/buildservice/internal/handlers"
	"github.com/DrummDaddy/buildservice/internal/migrator"
	"github.com/DrummDaddy/buildservice/internal/repository"
	_ "github.com/lib/pq"
	_ "modernc.org/sqlite"
)

func waitForDB(db *sql.DB, maxRetries int, delay time.Duration) error {
	for i := 0; i < maxRetries; i++ {
		if err := db.Ping(); err == nil {
			return nil
		}
		slog.Warn("Database not ready, retrying...",
			"attempt", i+1,
			"max_retries", maxRetries,
			"delay", delay)
		time.Sleep(delay)
	}
	return db.Ping()
}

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

	db, err := sql.Open(cfg.DBDriver, cfg.DBPath)
	if err != nil {
		slog.Error("Failed to open database:", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	slog.Info("Waiting for database to be ready...")
	if err := waitForDB(db, 10, 3*time.Second); err != nil {
		slog.Error("Failed to connect to database after retries", "error", err)
		os.Exit(1)
	}
	slog.Info("Connected to database", "driver", cfg.DBDriver)
	slog.Info("Connected to database", "driver", cfg.DBDriver)

	var migrationsURL string
	if cfg.DBDriver == "postgres" {
		migrationsURL = cfg.DBPath
	} else {
		migrationsURL = "sqlite://" + cfg.DBPath
	}

	if err := migrator.Run(migrationsURL, "./migrations"); err != nil {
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
