package main

import (
	"fmt"
	"net/http"

	"github.com/DrummDaddy/buildservice/internal/handlers"
	"github.com/DrummDaddy/buildservice/internal/models"
)

func main() {
	fmt.Println("BuildService API starting...")

	projectName := handlers.GetProjectName()
	fmt.Println("Project:", projectName)

	config := models.NewConfig()
	serviceInfo := handlers.GetServiceInfo(config)
	fmt.Println(serviceInfo)
	router := handlers.NewRouter()
	http.ListenAndServe(":8080", router)
}
