package drivers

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

func (s *Service) CreateDriver(
	userID string,
	req *CreateDriverRequest,
) error {

	userUUID, err := uuid.Parse(userID)

	if err != nil {
		return err
	}

	driver := models.Driver{
		UserID:        userUUID,
		VehicleNumber: req.VehicleNumber,
		Status:        models.DriverOffline,
	}

	return s.repo.CreateDriver(&driver)
}

func (s *Service) GoOnline(userID string) error {

	return s.repo.UpdateDriverStatus(
		userID,
		models.DriverOnline,
	)
}

func (s *Service) GoOffline(userID string) error {

	return s.repo.UpdateDriverStatus(
		userID,
		models.DriverOffline,
	)
}

func (s *Service) UpdateLocation(userID string, req *UpdateLocationRequest) error {

	return s.repo.UpdateDriverLocation(
		userID,
		req.Latitude,
		req.Longitude,
	)
}
