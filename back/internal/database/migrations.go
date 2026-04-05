package database

import (
	"github.com/walugembeabdulkareem/hospital/internal/models/auth"
	"gorm.io/gorm"
)

func CreateMigrations(db *gorm.DB) error {
	err := db.AutoMigrate(
		&auth.User{},
		&auth.Department{},
		&auth.Patient{},
		&auth.Role{},
		&auth.PatientVisit{},
	)
	return err
}
