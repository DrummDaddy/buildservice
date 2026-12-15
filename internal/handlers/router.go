package handlers

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/DrummDaddy/buildservice/internal/models"
	"github.com/DrummDaddy/buildservice/internal/repository"
)

func NewRouter(repo *repository.ProjectRepository) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", healthCheck)
	mux.HandleFunc("/project", func(w http.ResponseWriter, r *http.Request) {
		projectPrint(w, r, repo)
	})
	mux.HandleFunc("/project/{id}", func(w http.ResponseWriter, r *http.Request) {
		projectByID(w, r, repo)
	})
	return loggingMiddleware(mux)
}

func healthCheck(w http.ResponseWriter, r *http.Request) {
	_, err := w.Write([]byte("OK"))
	if err != nil {
		return
	}
}

func projectPrint(w http.ResponseWriter, r *http.Request, repo *repository.ProjectRepository) {
	switch r.Method {
	case http.MethodGet:
		projects, err := repo.GetAll(r.Context())
		if err != nil {
			http.Error(w, "Failed to get projects", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(projects)

	case http.MethodPost:
		var project models.Project
		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "Failed to read body", http.StatusBadRequest)
			return
		}
		defer r.Body.Close()

		if err := json.Unmarshal(body, &project); err != nil {
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
		}
		if project.Status == "" {
			project.Status = "planning"
		}

		if err := repo.Create(r.Context(), &project); err != nil {
			http.Error(w, "Failed to create project", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(project)

	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)

	}

}

func projectByID(w http.ResponseWriter, r *http.Request, repo *repository.ProjectRepository) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid project ID", http.StatusBadRequest)
		return
	}
	switch r.Method {
	case http.MethodGet:
		projects, err := repo.GetByID(r.Context(), id)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if projects == nil {
			http.Error(w, "Project not found", http.StatusNotFound)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(projects)

	case http.MethodDelete:
		if err := repo.Delete(r.Context(), id); err != nil {
			http.Error(w, "Failed to delete project", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")

	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Printf("[%s] %s %s\n", time.Now().Format("15:04:05"), r.Method, r.URL.Path)
		next.ServeHTTP(w, r)
	})
}
