package DataScoping

import (
	"github.com/walugembeabdulkareem/hospital/internal/constants/tittles"
	"github.com/walugembeabdulkareem/hospital/internal/models/auth"
	"gorm.io/gorm"
)

func ApplyScope(db *gorm.DB, user auth.User) *gorm.DB {
	switch user.Role.Name {
	case string(tittles.SuperAdminRole):
		//full access
		return db
	//admin only departmental data
	case string(tittles.AdminRole):
		return db.Where("department_id=?", user.DepartmentID)

	default:
		return db

	}
}
