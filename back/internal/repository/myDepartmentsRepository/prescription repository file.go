package myDepartmentsRepository

import (
	"github.com/walugembeabdulkareem/hospital/internal/models/departments"
	"gorm.io/gorm"
)

type PrescriptionRInterface interface {
	CreateNewPrescription(input *departments.Prescription) error
	FindAllPrescriptions() ([]departments.Prescription, error)
	FindAPrescription(id uint) (departments.Prescription, error)
	FindAllPrescriptionsByDoctorId(doctorId uint) ([]departments.Prescription, error)
	FindAllPrescriptionsInDepartmentID(departmentId uint) ([]departments.Prescription, error)
	FindPrescriptionByConsultationID(consultationID uint) (departments.Prescription, error)
}
type PrescriptionRepository struct {
	db *gorm.DB
}

// constructor
func NewPrescriptionRConstructor(db *gorm.DB) PrescriptionRInterface {
	return &PrescriptionRepository{
		db: db,
	}
}

func (r *PrescriptionRepository) CreateNewPrescription(input *departments.Prescription) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		err := tx.Create(input).Error
		if err != nil {
			return err
		}
		return nil
	})
}
func (r *PrescriptionRepository) FindAllPrescriptions() ([]departments.Prescription, error) {
	var prescriptions []departments.Prescription
	err := r.db.Preload("Consultation").Preload("Items.Product").Find(&prescriptions).Error
	return prescriptions, err
}
func (r *PrescriptionRepository) FindAPrescription(id uint) (departments.Prescription, error) {
	var prescription departments.Prescription
	err := r.db.Preload("Consultation").Preload("Items.Product").First(&prescription, id).Error
	return prescription, err
}
func (r *PrescriptionRepository) FindPrescriptionByConsultationID(consultationID uint) (departments.Prescription, error) {
	var prescription departments.Prescription
	err := r.db.Preload("Items.Product").Preload("Consultation").First(&prescription, consultationID).Error
	return prescription, err
}
func (r *PrescriptionRepository) FindAllPrescriptionsByDoctorId(doctorId uint) ([]departments.Prescription, error) {
	var prescriptions []departments.Prescription
	subQuery := r.db.Table("consultations").Select("id").Where("doctor_id=?", doctorId)
	err := r.db.Where("consultation_id IN (?)", subQuery).Preload("Consultation").Preload("Items.Product").Find(&prescriptions).Error
	return prescriptions, err
}
func (r *PrescriptionRepository) FindAllPrescriptionsInDepartmentID(departmentId uint) ([]departments.Prescription, error) {
	var prescriptions []departments.Prescription
	//am going to query patients->patientVisits->consultations->prescription->prescriptionItems using subqueries
	patientIDQuery := r.db.Table("patients").Select("id").Where("department_id=?", departmentId)
	visitsQuery := r.db.Table("patient_visits").Select("id").Where("patient_id IN (?", patientIDQuery)
	consultationQuery := r.db.Table("consultations").Select("id").Where("consultation_id IN (?)", visitsQuery)
	//to main query
	err := r.db.Table("prescriptions").Where("consultation_id IN (?)", consultationQuery).Preload("Consultation").Preload("Items.Product").Find(&prescriptions).Error
	return prescriptions, err

}
