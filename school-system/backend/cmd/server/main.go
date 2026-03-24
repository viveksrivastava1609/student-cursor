package main

import (
	"log"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	"school-system/backend/internal/config"
	"school-system/backend/internal/handlers"
	"school-system/backend/internal/repository"
)

func main() {
	cfg := config.Load()

	router := gin.Default()
	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{cfg.ClientURL},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept"},
		AllowCredentials: true,
	}))

	repo := repository.NewStudentRepository()
	handler := handlers.NewStudentHandlers(repo)
	handler.RegisterRoutes(router)

	log.Printf("backend listening on :%s", cfg.AppPort)
	if err := router.Run(":" + cfg.AppPort); err != nil {
		log.Fatalf("unable to start server: %v", err)
	}
}
