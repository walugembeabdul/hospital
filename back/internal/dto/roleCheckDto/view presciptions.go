package roleCheckDto

import "github.com/walugembeabdulkareem/hospital/internal/constants/tittles"

var ViewPrescriptions = map[string]bool{
	string(tittles.DoctorRole):     true,
	string(tittles.SuperAdminRole): true,
	string(tittles.AdminRole):      true,
	string(tittles.PharmacistRole): true,
	string(tittles.NurseRole):      true,
	string(tittles.DispenserRole):  true,
}
