package roleCheckDto

import "github.com/walugembeabdulkareem/hospital/internal/constants/tittles"

var CreateProductRoles = map[string]bool{
	string(tittles.SuperAdminRole): true,
	string(tittles.AdminRole):      true,
	string(tittles.PharmacistRole): true,
}
