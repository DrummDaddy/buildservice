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
	query := `INSERT INTO projects (id, name) VALUES ($1, $2) 
     RETURNING id`
	err := r.db.QueryRowContext(ctx, query, p.ID, p.Name).Scan(&p.ID)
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
	var projects []models.Project
	for rows.Next() {
		var p models.Project
		if err := rows.Scan(&p.ID, &p.Name); err != nil {
			return nil, err
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return projects, nil
}
