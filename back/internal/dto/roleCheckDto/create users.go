package roleCheckDto

import "github.com/walugembeabdulkareem/hospital/internal/constants/tittles"

var CreateUsers = map[string]bool{
	string(tittles.SuperAdminRole): true,
	string(tittles.AdminRole):      true,
}
