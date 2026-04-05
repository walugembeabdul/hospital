package user

import (
	"github.com/walugembeabdulkareem/hospital/internal/models/auth"
	"gorm.io/gorm"
)

type VisitationRInterface interface {
	CreateNewPatientVisit(input auth.PatientVisit) error
	FindPatientVisitById(id uint) (auth.PatientVisit, error)
	FindAllPatientVisits() ([]auth.PatientVisit, error)
}

type PatientVisitRepository struct {
	Db *gorm.DB
}

// constructor function
func NewPatientVisitRConstructor(Db *gorm.DB) VisitationRInterface {
	return &PatientVisitRepository{
		Db: Db,
	}
}
func (r *PatientVisitRepository) CreateNewPatientVisit(input auth.PatientVisit) error {

	//else save to db
	return r.Db.Create(&input).Error

}

func (r *PatientVisitRepository) FindPatientVisitById(id uint) (auth.PatientVisit, error) {
	var PatientVisit auth.PatientVisit
	err := r.Db.Preload("UserID").Preload("PatientID").First(&PatientVisit, id).Error
	return PatientVisit, err

}
func (r *PatientVisitRepository) FindAllPatientVisits() ([]auth.PatientVisit, error) {
	var PatientVisits []auth.PatientVisit
	err := r.Db.Preload("UserID").Preload("PatientID").Find(&PatientVisits).Error
	return PatientVisits, err
}
