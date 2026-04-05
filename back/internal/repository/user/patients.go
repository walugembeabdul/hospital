package user

import (
	"errors"
	"fmt"

	"github.com/walugembeabdulkareem/hospital/internal/models/auth"
	"gorm.io/gorm"
)

type PatientRInterface interface {
	CreateNewPatient(input auth.Patient) error
	FindPatientByEmail(email string) (auth.Patient, error)
	FindPatientById(id uint) (auth.Patient, error)
	FindAllPatients() ([]auth.Patient, error)
}

type PatientRepository struct {
	Db *gorm.DB
}

// constructor function
func NewPatientRConstructor(Db *gorm.DB) PatientRInterface {
	return &PatientRepository{
		Db: Db,
	}
}
func (r *PatientRepository) CreateNewPatient(input auth.Patient) error {
	//check if user email already exist in records
	_, exist := r.FindPatientByEmail(input.Email)
	if exist == nil {
		return fmt.Errorf("User Email:(%s) is already register", input.Email)
	}
	if !errors.Is(exist, gorm.ErrRecordNotFound) {
		return exist
	}
	//else save to db
	return r.Db.Create(&input).Error

}
func (r *PatientRepository) FindPatientByEmail(email string) (auth.Patient, error) {
	var patient auth.Patient
	err := r.Db.Where("email=?", email).Find(&patient).Error
	return patient, err

}
func (r *PatientRepository) FindPatientById(id uint) (auth.Patient, error) {
	var patient auth.Patient
	err := r.Db.First(&patient, id).Error
	return patient, err

}
func (r *PatientRepository) FindAllPatients() ([]auth.Patient, error) {
	var patients []auth.Patient
	err := r.Db.Find(&patients).Error
	return patients, err
}
