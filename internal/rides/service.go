package rides

import (
	"bike-backend/internal/models"

	"github.com/google/uuid"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{
		repo: repo,
	}
}

func (s *Service) CreateRide(userID string, req *CreateRideRequest) error {

	riderUUID, err := uuid.Parse(userID)

	if err != nil {
		return err
	}

	ride := models.Ride{
		RiderID:        riderUUID,
		PickupLocation: req.PickupLocation,
		DropLocation:   req.DropLocation,
		Status:         models.RideRequested,
	}

	return s.repo.CreareRide(&ride)
}
