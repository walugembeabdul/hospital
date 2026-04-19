package check

import "github.com/walugembeabdulkareem/hospital/internal/constants/tittles"

func IsValidUserRoleName(name tittles.RoleNameTitles) bool {
	switch name {
	case tittles.AdminRole, tittles.LabRole, tittles.UserRole, tittles.CashierRole, tittles.DispenserRole, tittles.DoctorRole, tittles.SuperAdminRole, tittles.NurseRole, tittles.PharmacistRole:
		return true
	default:
		return false
	}
}
