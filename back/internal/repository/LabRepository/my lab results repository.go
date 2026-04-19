package LabRepository

import (
	"github.com/walugembeabdulkareem/hospital/internal/models/departments"
	"gorm.io/gorm"
)

type LabResultRInterface interface {
	CreateNewLabResults(input departments.LabResult) error
	FindAllLabResults() ([]departments.LabResult, error)
	FindResultByID(id uint) (departments.LabResult, error)
}
type LabResultRepository struct {
	db *gorm.DB
}

func NewLabResultRConstructor(db *gorm.DB) LabResultRInterface {
	return &LabResultRepository{
		db: db,
	}
}
func (r *LabResultRepository) CreateNewLabResults(input departments.LabResult) error {
	return r.db.Create(&input).Error
}
func (r *LabResultRepository) FindAllLabResults() ([]departments.LabResult, error) {
	var results []departments.LabResult
	err := r.db.Preload("LabRequest").Preload("LabTechnologist").Find(&results).Error
	return results, err
}
func (r *LabResultRepository) FindResultByID(id uint) (departments.LabResult, error) {
	var result departments.LabResult
	err := r.db.Preload("LabRequest").Preload("LabTechnologist").First(&result, id).Error
	return result, err
}
