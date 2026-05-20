package models

import (
	"time"

	"github.com/google/uuid"
)

type DriverStatus string

const (
	DriverOffline DriverStatus = "offline"
	DriverOnline  DriverStatus = "online"
	DriverBusy    DriverStatus = "busy"
)

type Driver struct {
	ID         uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	CurrentLat float64   `gorm:"default:0"`

	CurrentLng float64 `gorm:"default:0"`

	UserID uuid.UUID `gorm:"type:uuid;unique;not null"`

	VehicleNumber string `gorm:"not null"`

	Status DriverStatus `gorm:"type:varchar(20);default:'offline'"`

	CreatedAt time.Time
}
