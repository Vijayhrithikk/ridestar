package models

import (
	"time"

	"github.com/google/uuid"
)

type RideStatus string

const (
	RideRequested RideStatus = "requested"
	RideAccepted  RideStatus = "accepted"
	RideStarted   RideStatus = "started"
	RideCompleted RideStatus = "completed"
	RideCancelled RideStatus = "cancelled"
)

type Ride struct {
	ID      uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	RiderID uuid.UUID `gorm:"type:uuid;not null"`

	DriverID *uuid.UUID `gorm:"type:uuid"`

	PickupLocation string `gorm:"not null"`

	DropLocation string `gorm:"not null"`

	Status RideStatus `gorm:"type:varchar(20);default:'requested'"`

	Fare float64 `gorm:"default:0"`

	CreatedAt time.Time
}
