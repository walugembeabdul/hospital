package MyDashboardRepository

import (
	"time"

	"github.com/walugembeabdulkareem/hospital/internal/constants/statuses"
	"github.com/walugembeabdulkareem/hospital/internal/constants/tittles"
	"github.com/walugembeabdulkareem/hospital/internal/dto/dashboard"
	"github.com/walugembeabdulkareem/hospital/internal/models/auth"
	"github.com/walugembeabdulkareem/hospital/internal/models/departments"
	"github.com/walugembeabdulkareem/hospital/internal/utilits/DataScoping"
	"gorm.io/gorm"
)

type DashBoardRInterface interface {
	GetAllDashboardStats(user auth.User) (dashboard.TotalDashBoardResponseDto, error)
}
type DashBoardRepository struct {
	db *gorm.DB
}

func NewDashBoardRepository(db *gorm.DB) DashBoardRInterface {
	return &DashBoardRepository{
		db: db,
	}
}
func (r *DashBoardRepository) GetAllDashboardStats(user auth.User) (dashboard.TotalDashBoardResponseDto, error) {
	var stats dashboard.TotalDashBoardResponseDto
	//total users
	consultationDb := DataScoping.ApplyConsultationFiltering(r.db, user)
	db := DataScoping.ApplyScope(r.db, user)
	db.Model(&auth.User{}).Count(&stats.TotalUsers)
	//total patients
	db.Model(auth.Patient{}).Count(&stats.TotalPatients)
	//totalpatient visits
	db.Model(&auth.PatientVisit{}).Count(&stats.TotalPatientVisits)
	//totalprescriptions
	db.Model(&departments.Prescription{}).Count(&stats.TotalPrescriptions)
	//total pending prescriptions
	db.Model(&departments.Prescription{}).Where("status=?", statuses.IsPendingPrescription).Count(&stats.TotalPendingPrescriptions)
	//total completed prescriptions
	db.Model(&departments.Prescription{}).Where("status=?", statuses.ISCompletedPrescription).Count(&stats.TotalCompletedPrescriptions)
	//total departments
	db.Model(&auth.Department{}).Count(&stats.TotalDepartments)
	//total number of doctors
	db.Joins("JOIN roles ON roles.id=users.role_id").Where("roles.name=?", string(tittles.DoctorRole)).Model(&auth.User{}).Count(&stats.TotalDoctors)
	//today's patient visits
	today := time.Now().Format("2006-01-02")
	db.Model(&auth.PatientVisit{}).Where("DATE (date)=?", today).Count(&stats.TotalTodayVisits)
	//total consultations
	consultationDb.Model(&departments.Consultation{}).Count(&stats.TotalConsultations)
	//today's consultations
	consultationDb.Model(&departments.Consultation{}).Where("DATE(created_at)=?", today).Count(&stats.TodayConsultations)
	return stats, nil
	//todays pending lab results
	//
}
