package mapping

import (
	"github.com/walugembeabdulkareem/hospital/internal/dto/patientDto"
	"github.com/walugembeabdulkareem/hospital/internal/models/auth"
)

func PatientResponseMap(patients []auth.Patient) []patientDto.PatientResponse {
	response := []patientDto.PatientResponse{}
	for _, p := range patients {
		response = append(response, patientDto.PatientResponse{
			Name:       p.Name,
			Email:      p.Email,
			Phone:      p.Phone,
			Status:     p.Status,
			Creator:    p.Creator.Name,
			NextOfKin:  p.NextOfKin,
			Department: p.Department.Name,
			ID:         p.ID,
		})
	}
	return response
}
