package handlers

import (
	"database/sql"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/DrummDaddy/buildservice/internal/repository"
	_ "modernc.org/sqlite"
)

func TestHealthCheck(t *testing.T) {

	req := httptest.NewRequest("GET", "/health", nil)

	w := httptest.NewRecorder()
	healthCheck(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200 got %d", w.Code)
	}
	if w.Body.String() != "OK" {
		t.Errorf("expected body OK got %s", w.Body.String())
	}
}

func TestProjectByID(t *testing.T) {

	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("failed to open test db: %v", err)
	}
	defer db.Close()

	_, err = db.Exec("CREATE TABLE projects (id INTEGER PRIMARY KEY, name TEXT NOT NULL )")
	if err != nil {
		t.Fatalf("failed to create table: %v", err)
	}
	_, err = db.Exec("INSERT INTO projects (id, name) VALUES (1, 'Тестовый')")
	if err != nil {
		t.Fatalf("failed to insert test data: %v", err)
	}
	repo := repository.NewProjectRepository(db)
	router := NewRouter(repo)

	tests := []struct {
		name           string
		method         string
		path           string
		expectedStatus int
	}{
		{
			name:           "existing project",
			method:         http.MethodGet,
			path:           "/project/1",
			expectedStatus: http.StatusOK,
		},
		{
			name:           "non-existing project",
			method:         http.MethodGet,
			path:           "/project/9999",
			expectedStatus: http.StatusNotFound,
		},
		{
			name:           "invalid ID",
			method:         http.MethodGet,
			path:           "/project/abc",
			expectedStatus: http.StatusBadRequest,
		},
	}
	for _, test := range tests {
		req := httptest.NewRequest(test.method, test.path, nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		if w.Code != test.expectedStatus {
			t.Errorf("expected status %d got %d", test.expectedStatus, w.Code)
		}
	}
}
