package database

import (
	"github.com/walugembeabdulkareem/hospital/internal/models/auth"
	"github.com/walugembeabdulkareem/hospital/internal/models/departments"
	"gorm.io/gorm"
)

func CreateMigrations(db *gorm.DB) error {
	err := db.AutoMigrate(
		&auth.User{},
		&auth.Department{},
		&auth.Patient{},
		&auth.Role{},
		&auth.PatientVisit{},
		&departments.Category{},
		&departments.Product{},
		&departments.Consultation{},
		&departments.LabRequest{},
		&departments.Prescription{},
		&departments.PrescriptionItem{},
		&departments.LabResult{},


	)
	return err
}
