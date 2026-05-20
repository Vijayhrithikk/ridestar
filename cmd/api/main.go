package main

import (
	"log"

	"bike-backend/internal/auth"
	"bike-backend/internal/config"
	"bike-backend/internal/database"
	"bike-backend/internal/drivers"
	"bike-backend/internal/rides"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.LoadConfig()

	database.ConnectDB(cfg)

	router := gin.Default()
	println("MAIN FILE RUNNING")
	auth.RegisterRoutes(router, cfg)
	rides.RegisterRoutes(router, cfg)
	drivers.RegisterRoutes(router, cfg)
	router.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "server running",
		})
	})
	log.Println(" DB Server running on Port", cfg.DB_PORT)

	router.Run(":" + cfg.PORT)
}
