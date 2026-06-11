package main

import (
	"log"

	"github.com/university/complaints-portal/internal/config"
	"github.com/university/complaints-portal/internal/database"
	"github.com/university/complaints-portal/internal/router"
)

// @title University Complaints Portal API
// @version 1.0
// @description REST API for the University Student Complaints Portal
// @host localhost:8080
// @BasePath /api/v1
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
func main() {
	cfg := config.Load()

	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}

	if err := database.Migrate(db); err != nil {
		log.Fatalf("failed to run migrations: %v", err)
	}

	if cfg.SeedData {
		if err := database.Seed(db); err != nil {
			log.Printf("warning: seed data failed: %v", err)
		}
	}

	r := router.Setup(db, cfg)

	log.Printf("🚀  Server starting on :%s  (env=%s)", cfg.Port, cfg.Env)
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
