package roleCheckDto

import "github.com/walugembeabdulkareem/hospital/internal/constants/tittles"

var CreatePatientConsultation = map[string]bool{
	string(tittles.DoctorRole): true,
}

var ViewPatientConsultation = map[string]bool{
	string(tittles.SuperAdminRole): true,
	string(tittles.AdminRole):      true,
	string(tittles.DoctorRole):     true,
}
