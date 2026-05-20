package auth

import (
	"bike-backend/internal/database"

	"bike-backend/internal/config"
	"bike-backend/internal/middleware"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.Engine, cfg *config.Config) {
	println("AUTH ROUTES REGISTERED")
	repo := NewRepository(database.DB)

	service := NewService(repo, cfg.JWT_SECRET)

	handler := NewHandler(service)

	authRoutes := router.Group("/auth")
	{
		authRoutes.POST("/signup", handler.SignUp)
		authRoutes.POST("/login", handler.Login)
		authRoutes.POST("/refresh", handler.RefreshToken)
		authRoutes.POST("/logout", handler.LogOut)
	}
	protected := router.Group("/user")

	protected.Use(middleware.AuthMiddleware(cfg.JWT_SECRET))
	{
		protected.GET("/profile", handler.Profile)
	}

	admin := router.Group("/admin")

	admin.Use(middleware.AuthMiddleware(cfg.JWT_SECRET))
	admin.Use(middleware.RoleMiddleware("admin"))
	{
		admin.GET("/dashboard", handler.Admin)
	}
}
