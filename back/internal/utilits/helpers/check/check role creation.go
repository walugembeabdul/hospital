package check

import (
	"github.com/walugembeabdulkareem/hospital/internal/constants/AllowedRoles"
	"github.com/walugembeabdulkareem/hospital/internal/constants/tittles"
)

func IsAmongTheRoles(role tittles.RoleNameTitles) bool {
	_, exist := AllowedRoles.RoleMap[string(role)]
	return exist
}
