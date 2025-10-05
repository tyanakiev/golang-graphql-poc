package database

import (
	"fmt"
	"go-poc/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func Connect(dsn string) error {
	var err error
	DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return fmt.Errorf("failed to connect to DB: %w", err)
	}
	return nil
}

func Migrate() error {
	return DB.AutoMigrate(&models.Movie{}, &models.Review{}, &models.Actor{}, &models.MovieActor{})
}
