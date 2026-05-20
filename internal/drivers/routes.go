package drivers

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

	driverRoutes := router.Group("/drivers")

	driverRoutes.Use(
		middleware.AuthMiddleware(cfg.JWT_SECRET),
	)

	{
		driverRoutes.POST("/", handler.CreateDriver)

		driverRoutes.POST("/online", handler.GoOnline)

		driverRoutes.POST("/offline", handler.GoOffline)

		driverRoutes.POST("/location", handler.UpdateLocation)
	}
}
