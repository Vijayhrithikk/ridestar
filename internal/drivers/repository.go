package drivers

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

func (r *Repository) CreateDriver(driver *models.Driver) error {

	return r.db.Create(driver).Error
}

func (r *Repository) GetOnlineDriver() (*models.Driver, error) {

	var driver models.Driver

	err := r.db.Where(
		"status = ?",
		models.DriverOnline,
	).First(&driver).Error

	if err != nil {
		return nil, err
	}

	return &driver, nil
}

func (r *Repository) UpdateDriverStatus(
	userID string,
	status models.DriverStatus,
) error {

	return r.db.Model(&models.Driver{}).
		Where("user_id = ?", userID).
		Update("status", status).Error
}

func (r *Repository) GetDriverByUserID(
	userID string,
) (*models.Driver, error) {

	var driver models.Driver

	err := r.db.Where(
		"user_id = ?",
		userID,
	).First(&driver).Error

	if err != nil {
		return nil, err
	}

	return &driver, nil
}

func (r *Repository) UpdateDriverLocation(
	userID string,
	lat float64,
	lng float64,
) error {

	return r.db.Model(&models.Driver{}).
		Where("user_id = ?", userID).
		Updates(map[string]interface{}{
			"current_lat": lat,
			"current_lng": lng,
		}).Error
}
