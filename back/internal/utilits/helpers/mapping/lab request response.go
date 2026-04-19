package mapping

import (
	"github.com/walugembeabdulkareem/hospital/internal/dto/departmentDto"
	"github.com/walugembeabdulkareem/hospital/internal/dto/labDto"
	"github.com/walugembeabdulkareem/hospital/internal/dto/patientDto"
	"github.com/walugembeabdulkareem/hospital/internal/models/departments"
)

func LabRequestResponseDtoToModel(request departments.LabRequest) labDto.LabRequestResponse {
	patientRespnse := patientDto.PatientResponse{
		ID:         request.PatientVisit.PatientID,
		Phone:      request.PatientVisit.Patient.Phone,
		Name:       request.PatientVisit.Patient.Name,
		Status:     request.PatientVisit.Patient.Status,
		Department: request.PatientVisit.Patient.Department.Name,
		Creator:    request.PatientVisit.Patient.Creator.Name,
	}

	visitresponse := patientDto.PatientVisitResponse{
		ID:      request.PatientVisit.ID,
		Patient: patientRespnse,
	}
	consultationResponse := departmentDto.ConsultationResponseDto{
		Doctor: request.Consultation.Doctor.Name,
		Notes:  request.Consultation.Notes,
		Name:   request.Consultation.Name,
	}
	return labDto.LabRequestResponse{
		ID:           request.ID,
		Name:         request.Name,
		Status:       request.Status,
		Date:         request.Date,
		Patient:      visitresponse,
		Consultation: consultationResponse,
	}
}
