package AllowedRoles

import "github.com/walugembeabdulkareem/hospital/internal/constants/tittles"

var RoleMap = map[string]tittles.RoleNameTitles{
	string(tittles.SuperAdminRole): tittles.SuperAdminRole,
	string(tittles.AdminRole):      tittles.AdminRole,
	string(tittles.NurseRole):      tittles.NurseRole,
	string(tittles.PharmacistRole): tittles.PharmacistRole,
	string(tittles.DispenserRole):  tittles.DispenserRole,
	string(tittles.CashierRole):    tittles.CashierRole,
	string(tittles.DoctorRole):     tittles.DoctorRole,
	string(tittles.UserRole):       tittles.UserRole,
	string(tittles.LabRole):        tittles.LabRole,
}
