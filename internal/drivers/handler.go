package drivers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
	}
}

func (h *Handler) CreateDriver(c *gin.Context) {

	var req CreateDriverRequest

	err := c.ShouldBindJSON(&req)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	userIDValue, exists := c.Get("user_id")

	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "user not found",
		})
		return
	}

	userID, ok := userIDValue.(string)

	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "invalid user id",
		})
		return
	}

	err = h.service.CreateDriver(userID, &req)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "driver created successfully",
	})
}

func (h *Handler) GoOnline(c *gin.Context) {

	userIDValue, _ := c.Get("user_id")

	userID := userIDValue.(string)

	err := h.service.GoOnline(userID)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "driver is now online",
	})
}

func (h *Handler) GoOffline(c *gin.Context) {

	userIDValue, _ := c.Get("user_id")

	userID := userIDValue.(string)

	err := h.service.GoOffline(userID)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "driver is now offline",
	})
}

func (h *Handler) UpdateLocation(c *gin.Context) {
	var req UpdateLocationRequest

	err := c.ShouldBindJSON(&req)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err,
		})
		return
	}
	userIdValue, _ := c.Get("user_id")

	userID := userIdValue.(string)

	err = h.service.UpdateLocation(userID, &req)
}
