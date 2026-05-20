package rides

import (
	"bike-backend/internal/config"
	"bike-backend/internal/database"
	"bike-backend/internal/drivers"
	"bike-backend/internal/middleware"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.Engine, cfg *config.Config) {

	repo := NewRepository(database.DB)
	driverRepo := drivers.NewRepository(database.DB)
	service := NewService(repo, driverRepo)

	handler := NewHandler(service)

	rideRoutes := router.Group("/rides")

	rideRoutes.Use(
		middleware.AuthMiddleware(cfg.JWT_SECRET),
	)

	{
		rideRoutes.POST("/", handler.CreateRide)
		rideRoutes.POST("/:id/start", handler.StartRide)

		rideRoutes.POST("/:id/complete", handler.CompleteRide)
	}
}
