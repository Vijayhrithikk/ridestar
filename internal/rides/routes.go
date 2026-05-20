package rides

import (
	"bike-backend/internal/config"
	"bike-backend/internal/database"
	"bike-backend/internal/middleware"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.Engine, cfg *config.Config) {

	repo := NewRepository(database.DB)

	service := NewService(repo)

	handler := NewHandler(service)

	rideRoutes := router.Group("/rides")

	rideRoutes.Use(
		middleware.AuthMiddleware(cfg.JWT_SECRET),
	)

	{
		rideRoutes.POST("/", handler.CreateRide)
	}
}
