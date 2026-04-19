package roleCheckDto

import "github.com/walugembeabdulkareem/hospital/internal/constants/tittles"

var CreateLabRequestAllowedRoles = map[string]bool{
	string(tittles.SuperAdminRole): true,
	string(tittles.AdminRole):      true,
	string(tittles.DoctorRole):     true,
}
