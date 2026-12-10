package handlers

import (
	"fmt"

	"github.com/DrummDaddy/buildservice/internal/config"
	"github.com/DrummDaddy/buildservice/internal/models"
)

func GetProjectName() string {
	p := models.Project{ID: 1, Name: "ЖК солнечный"}
	return p.Name
}

func GetServiceInfo(cfg *config.Config) string {
	return fmt.Sprintf("Service: %s, Port: %s", cfg.AppName, cfg.AppPort)
}

func GetProjects() []models.Project {
	var projects []models.Project
	projects = append(projects, models.Project{
		ID:   2,
		Name: "ЖК Просторный",
	})
	projects = append(projects, models.Project{
		ID:   3,
		Name: "ЖК Ясная Поляна",
	})
	return projects

}
