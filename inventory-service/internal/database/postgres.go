package database

import (
	"booking-platform/inventory-service/internal/model"
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func Connect(dsn string) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	if err := db.AutoMigrate(&model.Flight{}, &model.Hotel{}, &model.HotelRoom{}); err != nil {
		return nil, err
	}

	log.Println("Connected to PostgreSQL and migrated inventory schema")
	return db, nil
}