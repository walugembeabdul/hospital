package mapping

import (
	"github.com/walugembeabdulkareem/hospital/internal/dto/departmentDto"
	"github.com/walugembeabdulkareem/hospital/internal/models/departments"
)

func MapConsultationResponseDto(consultation []departments.Consultation) []departmentDto.ConsultationResponseDto {
	response := []departmentDto.ConsultationResponseDto{}
	for _, c := range consultation {
		response = append(response, departmentDto.ConsultationResponseDto{
			Name:         c.Name,
			Notes:        c.Notes,
			Doctor:       c.Doctor.Name,
			PatientVisit: c.PatientVisit.Patient.Name,
		})
	}
	return response
}
