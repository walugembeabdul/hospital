package patientDto

import "github.com/walugembeabdulkareem/hospital/internal/constants/statuses"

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
	ID         uint
	Name       string `json:"name"`
	Email      string `json:"email"`
	Phone      string `json:"phone"`
	NextOfKin  string `json:"nok"`
	Status     string `json:"status"`
	Creator    string `json:"creator"`
	Department string `json:"department"`
}
