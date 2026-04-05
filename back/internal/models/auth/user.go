package auth

import (
	"time"

	"gorm.io/gorm"
)

type Department struct {
	gorm.Model
	Name      string `gorm:"not null;type:varchar(100);uniqueIndex"`
	CreatedBy uint
	Creator   *User `gorm:"foreignKey:CreatedBy"`
}
type Role struct {
	gorm.Model
	Name      string `gorm:"not null;type:varchar(100);uniqueIndex"`
	CreatedBy uint
	Creator   *User `gorm:"foreignKey:CreatedBy"`
}
type User struct {
	gorm.Model
	Name         string `gorm:"index;"`
	Email        string `gorm:"not null;type:varchar(100);uniqueIndex"`
	Password     string `gorm:"not null"`
	RoleID       uint
	Role         Role `gorm:"foreignKey:RoleID"`
	DepartmentID uint
	Department   Department `gorm:"foreignKey:DepartmentID"`
	Status       string
}
type Patient struct {
	gorm.Model
	Name         string
	Email        string `gorm:"not null;type:varchar(100);uniqueIndex"`
	Phone        string
	Status       string
	NextOfKin    string
	CreatedBy    uint
	Creator      User `gorm:"foreignKey:CreatedBy"`
	DepartmentId uint
	Department   Department `gorm:"foreignKey:DepartmentID"`
}
type PatientVisit struct {
	gorm.Model
	Date      time.Time
	PatientID uint
	Patient   Patient `gorm:"foreignKey:PatientID"`
	UserID    uint
	CreatedBy uint
	Creator   User `gorm:"foreignKey:CreatedBy"`
}
