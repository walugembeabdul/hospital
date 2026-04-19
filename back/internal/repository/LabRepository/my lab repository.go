package LabRepository

import (
	"github.com/walugembeabdulkareem/hospital/internal/models/departments"
	"gorm.io/gorm"
)

type LabRequestRInterface interface {
	CreateNewLabRequest(input departments.LabRequest) error
	GetAllLabRequests() ([]departments.LabRequest, error)
	FindLabRequestById(id uint) (departments.LabRequest, error)
	FindAllRequestsInDepartment(departmentID uint) ([]departments.LabRequest, error)
	FindAllRequestsByDoctor(DoctorID uint) ([]departments.LabRequest, error)
}
type LabRequestRepository struct {
	db *gorm.DB
}

func NewLabRequestRConstructor(db *gorm.DB) LabRequestRInterface {
	return &LabRequestRepository{
		db: db,
	}
}
func (r *LabRequestRepository) CreateNewLabRequest(input departments.LabRequest) error {
	return r.db.Create(&input).Error
}
func (r *LabRequestRepository) GetAllLabRequests() ([]departments.LabRequest, error) {
	var requests []departments.LabRequest
	err := r.db.Preload("PatientVisit").Find(&requests).Error
	return requests, err
}
func (r *LabRequestRepository) FindLabRequestById(id uint) (departments.LabRequest, error) {
	var request departments.LabRequest
	err := r.db.Preload("PatientVisit").First(&request, id).Error
	return request, err
}
func (r *LabRequestRepository) FindAllRequestsInDepartment(departmentID uint) ([]departments.LabRequest, error) {
	var requests []departments.LabRequest
	err := r.db.Table("lab_requests").Joins("JOIN patient_visits ON patient_visits.id=lab_requests.visit_id").Joins("JOIN patients ON patients.id=patient_visits.patient_id").Where("department_id=?", departmentID).Find(&requests).Error

	return requests, err
}
func (r *LabRequestRepository) FindAllRequestsByDoctor(DoctorID uint) ([]departments.LabRequest, error) {
	var requests []departments.LabRequest
	err := r.db.Table("lab_requests").Joins("JOIN consultations ON consultations.id=lab_requests.consultation_id").Where("consultations.doctor_id=?", DoctorID).Preload("PatientVisit").Find(&requests).Error
	return requests, err
}
