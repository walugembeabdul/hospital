package mapping

import (
	"github.com/walugembeabdulkareem/hospital/internal/dto/patientDto"
	"github.com/walugembeabdulkareem/hospital/internal/models/auth"
)

func MapPatientVisitToDto(visits []auth.PatientVisit) []patientDto.PatientVisitResponse {
	response := []patientDto.PatientVisitResponse{}

	for _, v := range visits {
		patientResponse := patientDto.PatientResponse{
			Name:       v.Patient.Name,
			Phone:      v.Patient.Phone,
			Department: v.Patient.Department.Name,
		}
		response = append(response, patientDto.PatientVisitResponse{
			ID:      v.ID,
			Date:    v.Date,
			Creator: v.Creator.Name,
			Patient: patientResponse,
		})
	}
	return response
}
func MapAPatientVisitToDto(v auth.PatientVisit) patientDto.PatientVisitResponse {
	patientResponse := patientDto.PatientResponse{
		Name:       v.Patient.Name,
		Phone:      v.Patient.Phone,
		Department: v.Patient.Department.Name,
	}
	return patientDto.PatientVisitResponse{
		ID:      v.ID,
		Date:    v.Date,
		Creator: v.Creator.Name,
		Patient: patientResponse,
	}
}
