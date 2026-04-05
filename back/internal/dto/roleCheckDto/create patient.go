package roleCheckDto

import "github.com/walugembeabdulkareem/hospital/internal/constants/tittles"

var CreatePatientRoles = map[string]bool{
	string(tittles.AdminRole):      true,
	string(tittles.DispenserRole):  true,
	string(tittles.DoctorRole):     true,
	string(tittles.SuperAdminRole): true,
}
var ViewPatients = map[string]bool{
	string(tittles.AdminRole):      true,
	string(tittles.DispenserRole):  true,
	string(tittles.DoctorRole):     true,
	string(tittles.SuperAdminRole): true,
}
var ViewSinglePatient = map[string]bool{
	string(tittles.AdminRole):      true,
	string(tittles.DispenserRole):  true,
	string(tittles.DoctorRole):     true,
	string(tittles.SuperAdminRole): true,
}
