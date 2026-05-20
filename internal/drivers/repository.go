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
