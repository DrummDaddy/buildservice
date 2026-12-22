package models

import "time"

type Order struct {
	ID        int       `json:"id"`
	ProjectID int       `json:"project_id"`
	Material  string    `json:"material"`
	Quantity  float64   `json:"quantity"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}
