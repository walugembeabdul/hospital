package labDto

import (
	"time"

	"github.com/walugembeabdulkareem/hospital/internal/dto/authdto"
	"github.com/walugembeabdulkareem/hospital/internal/dto/departmentDto"
	"github.com/walugembeabdulkareem/hospital/internal/dto/patientDto"
)

type CreateLabRequestDto struct {
	Name   string    `json:"name" binding:"required"`
	Status string    `json:"status" binding:"required"`
	Date   time.Time `json:"date" binding:"required"`
}
type LabRequestResponse struct {
	ID           uint                                  `json:"id"`
	Name         string                                `json:"name"`
	Patient      patientDto.PatientVisitResponse       `json:"patient"`
	Status       string                                `json:"status"`
	Date         time.Time                             `json:"date"`
	Consultation departmentDto.ConsultationResponseDto `json:"consultation"`
}
type CreateLabResultDto struct {
	Findings    string `json:"findings" binding:"required"`
	Explanation string `json:"explanation" binding:"required"`
}
type LabResult struct {
	ID              uint                    `json:"id"`
	Findings        string                  `json:"findings"`
	Explanation     string                  `json:"explanation"`
	LabTechnologist authdto.UserResponseDto `json:"lab_technologist"`
	Request         LabRequestResponse      `json:"request"`
}
