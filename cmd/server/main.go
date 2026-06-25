package main

import (
	"log"
	"task-tracker/internal/config"
	"task-tracker/internal/database"
	"task-tracker/internal/router"
	_ "task-tracker/docs"
)

// @title Task Tracker API
// @version 1.0
// @description Медицинская информационная система - трекер задач.
// @host localhost:8080
// @BasePath /api/v1
func main() {
	cfg := config.Load()

	db, err := database.NewPostgresPool(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	if err := database.RunMigrations(db); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	database.SeedSystemTags(db)

	r := router.SetupRouter(db)
	log.Printf("Starting server on %s", cfg.ServerAddress)
	if err := r.Run(cfg.ServerAddress); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
