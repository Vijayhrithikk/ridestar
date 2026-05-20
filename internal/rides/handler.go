package rides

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

func (h *Handler) CreateRide(c *gin.Context) {
	var req CreateRideRequest

	err := c.ShouldBindJSON(&req)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "invalid request",
		})
		return
	}

	UserValue, exists := c.Get("user_id")

	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "user not found",
		})
		return
	}

	UserID, ok := UserValue.(string)

	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "invalid user id",
		})
	}

	err = h.service.CreateRide(UserID, &req)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Ride successfully created",
	})

}

func (h *Handler) StartRide(c *gin.Context) {

	rideID := c.Param("id")

	userIDValue, _ := c.Get("user_id")

	userID := userIDValue.(string)

	err := h.service.StartRide(
		userID,
		rideID,
	)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "ride started",
	})
}

func (h *Handler) CompleteRide(c *gin.Context) {

	rideID := c.Param("id")

	userIDValue, _ := c.Get("user_id")

	userID := userIDValue.(string)

	err := h.service.CompleteRide(
		userID,
		rideID,
	)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "ride completed",
	})
}
