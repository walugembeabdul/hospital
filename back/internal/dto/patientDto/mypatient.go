package patientDto

import (
	"time"

	"github.com/walugembeabdulkareem/hospital/internal/constants/statuses"
)

type CreatePatientDto struct {
	Name         string                   `json:"name" binding:"required"`
	Email        string                   `json:"email" binding:"email"`
	Phone        string                   `json:"phone"`
	Status       statuses.PatientStatuses `json:"status" binding:"required"`
	NextOfKin    string                   `json:"nok"`
	CreatedBy    uint                     `json:"created_by"`
	DepartmentId uint                     `json:"department_id"`
}
type PatientResponse struct {
	ID         uint   `json:"id"`
	Name       string `json:"name"`
	Email      string `json:"email"`
	Phone      string `json:"phone"`
	NextOfKin  string `json:"nok"`
	Status     string `json:"status"`
	Creator    string `json:"creator"`
	Department string `json:"department"`
}

type CreatePatientVisitDto struct {
	Date      time.Time `json:"date" binding:"required"`
	PatientId uint      `json:"patient_id" binding:"required"`
}

type PatientVisitResponse struct {
	ID      uint `json:"id"`
	Patient PatientResponse
	Date    time.Time
	Creator string
}
type VisitResponseDto struct {
	Date    time.Time `json:"date"`
	Creator string    `json:"creator"`
	ID      uint      `json:"id"`
}
type PatientVisitDetailResponseDto struct {
	Patient PatientResponse    `json:"patient"`
	Visit   []VisitResponseDto `json:"visit"`
}
