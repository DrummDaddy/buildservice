package main

import (
	"database/sql"
	"fmt"
	"github.com/DrummDaddy/buildservice/internal/handlers"
	"github.com/DrummDaddy/buildservice/internal/repository"
	"log"
	_ "modernc.org/sqlite"
	"net/http"
)

func main() {
	fmt.Println("BuildService API starting...")

	db, err := sql.Open("sqlite", "./buildservice.db")
	if err != nil {
		log.Fatal("Failed to open database:", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatal("Failed to ping database:", err)
	}
	fmt.Println("Connected to database")

	createTableSQL := `
      CREATE TABLE IF NOT EXISTS projects (
          id INTEGER PRIMARY KEY, 
          name TEXT NOT NULL 
      );`

	if _, err := db.Exec(createTableSQL); err != nil {
		log.Fatal("Failed to create table:", err)
	}

	fmt.Println("Database table ready")

	repo := repository.NewProjectRepository(db)

	router := handlers.NewRouter(repo)

	fmt.Println("Server starting on :8080")
	if err := http.ListenAndServe(":8080", router); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
