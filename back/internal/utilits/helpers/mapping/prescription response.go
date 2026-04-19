package mapping

import (
	"github.com/walugembeabdulkareem/hospital/internal/dto/departmentDto"
	"github.com/walugembeabdulkareem/hospital/internal/models/departments"
)

func MapPrescriptionResponse(p departments.Prescription) departmentDto.PrescriptionResponseDto {
	items := make([]departmentDto.PrescriptionItemsResponseDto, 0)
	for _, item := range p.Items {
		items = append(items, departmentDto.PrescriptionItemsResponseDto{
			ID:       item.ID,
			Product:  item.Product.Name,
			Quantity: item.Quantity,
			Dosage:   item.Dosage,
		})
	}
	//map consultations
	consultation := departmentDto.ConsultationResponseDto{
		ID:           p.ConsultationID,
		Doctor:       p.Consultation.Doctor.Name,
		PatientVisit: p.Consultation.PatientVisit.Patient.Name,
	}
	//add to main prescription
	return departmentDto.PrescriptionResponseDto{
		ID:           p.ID,
		Consultation: consultation,
		Items:        items,
		Notes:        p.Notes,
		History:      p.History,
		Status:       p.Status,
	}
}
