package DataScoping

import (
	"github.com/walugembeabdulkareem/hospital/internal/constants/tittles"
	"github.com/walugembeabdulkareem/hospital/internal/models/auth"
	"gorm.io/gorm"
)

func ApplyConsultationFiltering(db *gorm.DB, user auth.User) *gorm.DB {
	switch user.Role.Name {
	case string(tittles.SuperAdminRole):
		return db

	case string(tittles.AdminRole):
		return db.Joins("JOIN patient_visits On Patient_Visits.id=consultations.visit_id").Joins("JOIN patients ON patients.id=patient_visits.patient_id").Where("patients.department_id=?", user.DepartmentID)
	case string(tittles.DoctorRole):
		return db.Where("doctor_id=?", user.ID)
	default:
		return db
	}

}
