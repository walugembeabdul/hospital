package departmentDto

import "github.com/walugembeabdulkareem/hospital/internal/constants/statuses"

type CreateConsultationDto struct {
	Name  string `json:"name" binding:"required"`
	Notes string `json:"notes" binding:"required"`
}
type ConsultationResponseDto struct {
	ID           uint   `json:"id"`
	Name         string `json:"name"`
	Notes        string `json:"notes"`
	Doctor       string `json:"doctor"`
	PatientVisit string `json:"patient_visit"`
}
type CreatePrescriptionDto struct {
	Diagnosis string                       `json:"diagnosis" binding:"required"`
	Notes     string                       `json:"notes" binding:"required"`
	History   string                       `json:"history"`
	Status    statuses.PrescriptionStatus  `json:"status" binding:"required"`
	Items     []CreatePrescriptionItemsDto `json:"items"`
}
type CreatePrescriptionItemsDto struct {
	ProductId uint `json:"product_id" binding:"required"`

	Quantity int    `json:"quantity" binding:"required"`
	Dosage   string `json:"dosage" binding:"required"`
}
type PrescriptionResponseDto struct {
	ID           uint                           `json:"id"`
	Consultation ConsultationResponseDto        `json:"consultation"`
	Diagnosis    string                         `json:"diagnosis"`
	Notes        string                         `json:"notes"`
	History      string                         `json:"history"`
	Status       string                         `json:"status"`
	Items        []PrescriptionItemsResponseDto `json:"items"`
}
type PrescriptionItemsResponseDto struct {
	ID       uint   `json:"id"`
	Product  string `json:"product"`
	Quantity int    `json:"quantity"`
	Dosage   string `json:"dosage"`
}
