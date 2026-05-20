package database

import (
	"bike-backend/internal/config"
	"bike-backend/internal/models"
	"fmt"
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDB(cfg *config.Config) {
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=%s",
		cfg.DB_HOST,
		cfg.DB_USER,
		cfg.DB_PASSWORD,
		cfg.DB_NAME,
		cfg.DB_PORT,
		cfg.DB_SSLMODE)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})

	if err != nil {
		log.Fatal("Failed to Connect to database", err)
	}

	log.Println("Database Connected")

	err = db.AutoMigrate(
		&models.User{},
		&models.RefreshToken{},
		&models.Ride{},
		&models.Driver{},
	)
	if err != nil {
		log.Fatal("Migration Failed")
	}
	DB = db
}
