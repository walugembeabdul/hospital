package MypatientRepository

import (
	"github.com/walugembeabdulkareem/hospital/internal/models/auth"
	"gorm.io/gorm"
)

type PatientVisitRInterface interface {
	CreateNewPatientVisit(input auth.PatientVisit) error
	FindPatientVisitById(id uint) (auth.PatientVisit, error)
	FindAllPatientsVisit() ([]auth.PatientVisit, error)
	FindAllPatientVisitsByCreator(creatorId uint) ([]auth.PatientVisit, error)
	FindAllPatientsVisitsByPatientID(patientId uint) ([]auth.PatientVisit, error)
	FindAllPatientsByPatientDepartmentID(departmentID uint) ([]auth.PatientVisit, error)
}

type PatientVisitRepository struct {
	db *gorm.DB
}

func NewPatientVisitRConstructor(db *gorm.DB) PatientVisitRInterface {
	return &PatientVisitRepository{
		db: db,
	}
}
func (r *PatientVisitRepository) CreateNewPatientVisit(input auth.PatientVisit) error {
	return r.db.Create(&input).Error

}
func (r *PatientVisitRepository) FindPatientVisitById(id uint) (auth.PatientVisit, error) {
	var visit auth.PatientVisit
	err := r.db.Preload("Patient").Preload("Creator").First(&visit, id).Error
	return visit, err
}
func (r *PatientVisitRepository) FindAllPatientsVisit() ([]auth.PatientVisit, error) {
	var visits []auth.PatientVisit
	err := r.db.Preload("Patient").Preload("Creator").Find(&visits).Error
	return visits, err

}
func (r *PatientVisitRepository) FindAllPatientVisitsByCreator(creatorId uint) ([]auth.PatientVisit, error) {
	var visits []auth.PatientVisit
	err := r.db.Preload("Patient").Preload("Creator").Where("Created_By =?", creatorId).Find(&visits).Error
	return visits, err
}
func (r *PatientVisitRepository) FindAllPatientsVisitsByPatientID(patientId uint) ([]auth.PatientVisit, error) {
	var visits []auth.PatientVisit
	err := r.db.Preload("Patient").Preload("Creator").Where("patient_id=?", patientId).Find(&visits).Error
	return visits, err
}
func (r *PatientVisitRepository) FindAllPatientsByPatientDepartmentID(departmentID uint) ([]auth.PatientVisit, error) {
	//use join on patients table using patient id to access department id
	var visits []auth.PatientVisit
	err := r.db.Table("patient_visits").Joins("JOIN patients ON patients.patient_id=patient_visits.patient_id").Where("department_id?=", departmentID).Preload("Creator").Preload("Patient").Find(&visits).Error
	return visits, err
}
