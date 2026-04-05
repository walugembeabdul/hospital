package MypatientRepository

import (
	"errors"
	"fmt"

	"github.com/walugembeabdulkareem/hospital/internal/models/auth"
	"gorm.io/gorm"
)

type PatientRInterface interface {
	CreateNewPatient(input auth.Patient) error
	FindPatientByEmail(email string) (auth.Patient, error)
	FindPatientByID(id uint) (auth.Patient, error)
	FindAllPatients() ([]auth.Patient, error)
	FindAllPatientsByCreatorId(creatorId uint) ([]auth.Patient, error)
	FindPatientsByDepartmentId(departmentId uint) ([]auth.Patient, error)
}
type PatientRepository struct {
	Db *gorm.DB
}

// constructor
func NewPatientRConstructor(Db *gorm.DB) PatientRInterface {
	return &PatientRepository{
		Db: Db,
	}
}
func (r *PatientRepository) FindPatientsByDepartmentId(departmentId uint) ([]auth.Patient, error) {
	var patients []auth.Patient
	err := r.Db.Preload("Department").Preload("Creator").Where("department_id = ?", departmentId).Find(&patients).Error
	return patients, err
}

func (r *PatientRepository) FindAllPatientsByCreatorId(creatorId uint) ([]auth.Patient, error) {
	//TODO implement me
	var patients []auth.Patient
	err := r.Db.Preload("Department").Preload("Creator").Where("CreatedBy=?", creatorId).Find(&patients).Error
	return patients, err
}
func (r *PatientRepository) CreateNewPatient(input auth.Patient) error {
	//check if user already exists in db
	_, err := r.FindPatientByEmail(input.Email)
	if err == nil {
		return fmt.Errorf("this patient email :%s already exists", input.Email)

	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	return r.Db.Create(&input).Error
}
func (r *PatientRepository) FindPatientByEmail(email string) (auth.Patient, error) {
	var patient auth.Patient
	err := r.Db.Preload("Creator").Preload("Department").Where("email=?", email).First(&patient).Error
	return patient, err
}
func (r *PatientRepository) FindPatientByID(id uint) (auth.Patient, error) {
	var patient auth.Patient
	err := r.Db.Preload("Department").Preload("Creator").First(&patient, id).Error
	return patient, err
}
func (r *PatientRepository) FindAllPatients() ([]auth.Patient, error) {
	var patients []auth.Patient
	err := r.Db.Preload("Department").Preload("Creator").Find(&patients).Error
	return patients, err
}
