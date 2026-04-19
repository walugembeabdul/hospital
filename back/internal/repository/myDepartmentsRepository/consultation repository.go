package myDepartmentsRepository

import (
	"github.com/walugembeabdulkareem/hospital/internal/models/departments"
	"gorm.io/gorm"
)

type ConsultationRInterface interface {
	CreateNewConsultation(input departments.Consultation) error
	FindAllConsultations() ([]departments.Consultation, error)
	FindConsultationById(id uint) (departments.Consultation, error)
	FindAllConsultationsByDoctorID(doctorID uint) ([]departments.Consultation, error)
	FindAllConsultationInDoctorDepartment(departmentId uint) ([]departments.Consultation, error)
}
type ConsultationRepository struct {
	db *gorm.DB
}

// constructor
func NewConsultationRConstructor(db *gorm.DB) ConsultationRInterface {
	return &ConsultationRepository{
		db: db,
	}
}
func (r *ConsultationRepository) CreateNewConsultation(input departments.Consultation) error {
	return r.db.Create(&input).Error
}
func (r *ConsultationRepository) FindAllConsultations() ([]departments.Consultation, error) {
	var consultations []departments.Consultation
	err := r.db.Preload("Doctor").Preload("PatientVisit").Find(&consultations).Error
	return consultations, err
}
func (r *ConsultationRepository) FindConsultationById(id uint) (departments.Consultation, error) {
	var consultation departments.Consultation
	err := r.db.Preload("Doctor").Preload("PatientVisit").First(&consultation, id).Error
	return consultation, err
}
func (r *ConsultationRepository) FindAllConsultationInDoctorDepartment(departmentId uint) ([]departments.Consultation, error) {
	var consultations []departments.Consultation
	err := r.db.Table("consultations").Joins("JOIN users ON users.id = consultations.doctor_id").Where("users.department_id=?", departmentId).Preload("Doctor").Preload("PatientVisit").Find(&consultations).Error
	return consultations, err
	//alternatively
	//using preload
	//err := r.db.
	//	Preload("Doctor").
	//	Preload("PatientVisit").
	//	Joins("Doctor").
	//	Where("Doctor.department_id = ?", departmentID).
	//	Find(&consultations)
}
func (r *ConsultationRepository) FindAllConsultationsByDoctorID(doctorID uint) ([]departments.Consultation, error) {
	var consultatons []departments.Consultation
	err := r.db.Preload("Doctor").Preload("PatientVisit").Where("doctor_id=?", doctorID).Find(&consultatons).Error
	return consultatons, err
}
