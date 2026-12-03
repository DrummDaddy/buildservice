package repository

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/DrummDaddy/buildservice/internal/models"
)

type ProjectRepository struct {
	db *sql.DB
}

func NewProjectRepository(db *sql.DB) *ProjectRepository {
	return &ProjectRepository{db: db}
}

func (r *ProjectRepository) Create(ctx context.Context, p *models.Project) error {
	query := `INSERT INTO projects (id, name) VALUES (?, ?) 
     RETURNING id`
	_, err := r.db.ExecContext(ctx, query, p.ID, p.Name)
	if err != nil {
		return fmt.Errorf("failed to create project: %w", err)

	}
	return nil
}

func (r *ProjectRepository) GetAll(ctx context.Context) ([]models.Project, error) {
	rows, err := r.db.QueryContext(ctx, "SELECT id, name FROM projects")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	projects := make([]models.Project, 0)
	for rows.Next() {
		var p models.Project
		if err := rows.Scan(&p.ID, &p.Name); err != nil {
			return nil, fmt.Errorf("failed to sacan project: %w", err)
		}
		projects = append(projects, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error during rows iteration: %w", err)
	}
	return projects, nil
}
