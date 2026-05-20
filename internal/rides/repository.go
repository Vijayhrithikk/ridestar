package rides

import (
	"bike-backend/internal/models"

	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{
		db: db,
	}
}

func (r *Repository) CreateRide(ride *models.Ride) (*models.Ride, error) {
	err := r.db.Create(ride).Error
	if err != nil {
		return nil, err
	}

	return ride, nil
}

func (r *Repository) AssignDriver(
	rideID string,
	driverID string,
) error {

	return r.db.Model(&models.Ride{}).
		Where("id = ?", rideID).
		Updates(map[string]interface{}{
			"driver_id": driverID,
			"status":    models.RideAccepted,
		}).Error
}

func (r *Repository) GetRideByID(
	rideID string,
) (*models.Ride, error) {

	var ride models.Ride

	err := r.db.Where(
		"id = ?",
		rideID,
	).First(&ride).Error

	if err != nil {
		return nil, err
	}

	return &ride, nil
}

func (r *Repository) UpdateRideStatus(
	rideID string,
	status models.RideStatus,
) error {

	return r.db.Model(&models.Ride{}).
		Where("id = ?", rideID).
		Update("status", status).Error
}
