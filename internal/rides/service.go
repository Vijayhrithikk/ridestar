package rides

import (
	"bike-backend/internal/drivers"
	"bike-backend/internal/models"

	"errors"

	"github.com/google/uuid"
)

type Service struct {
	repo       *Repository
	driverRepo *drivers.Repository
}

func NewService(repo *Repository, driverRepo *drivers.Repository) *Service {
	return &Service{
		repo:       repo,
		driverRepo: driverRepo,
	}
}

func (s *Service) CreateRide(
	userID string,
	req *CreateRideRequest,
) error {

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

	createdRide, err := s.repo.CreateRide(&ride)

	if err != nil {
		return err
	}

	driver, err := s.driverRepo.GetOnlineDriver()

	if err != nil {
		return nil
	}

	err = s.repo.AssignDriver(
		createdRide.ID.String(),
		driver.ID.String(),
	)

	if err != nil {
		return err
	}

	err = s.driverRepo.UpdateDriverStatus(
		driver.UserID.String(),
		models.DriverBusy,
	)

	if err != nil {
		return err
	}

	return nil
}

func (s *Service) StartRide(
	userID string,
	rideID string,
) error {

	driver, err := s.driverRepo.GetDriverByUserID(userID)

	if err != nil {
		return err
	}

	ride, err := s.repo.GetRideByID(rideID)

	if err != nil {
		return err
	}

	if ride.DriverID == nil {
		return errors.New("ride has no driver assigned")
	}

	if ride.DriverID.String() != driver.ID.String() {
		return errors.New("not your ride")
	}

	if ride.Status != models.RideAccepted {
		return errors.New("ride cannot be started")
	}

	return s.repo.UpdateRideStatus(
		rideID,
		models.RideStarted,
	)
}

func (s *Service) CompleteRide(
	userID string,
	rideID string,
) error {

	driver, err := s.driverRepo.GetDriverByUserID(userID)

	if err != nil {
		return err
	}

	ride, err := s.repo.GetRideByID(rideID)

	if err != nil {
		return err
	}

	if ride.DriverID == nil {
		return errors.New("ride has no driver assigned")
	}

	if ride.DriverID.String() != driver.ID.String() {
		return errors.New("not your ride")
	}

	if ride.Status != models.RideStarted {
		return errors.New("ride is not started")
	}

	err = s.repo.UpdateRideStatus(
		rideID,
		models.RideCompleted,
	)

	if err != nil {
		return err
	}

	return s.driverRepo.UpdateDriverStatus(
		driver.UserID.String(),
		models.DriverOnline,
	)
}
