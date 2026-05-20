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

func (r *Repository) CreareRide(ride *models.Ride) error {
	return r.db.Create(ride).Error
}
