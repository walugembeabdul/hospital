package home

import (
	"github.com/walugembeabdulkareem/hospital/internal/models/auth"
	"gorm.io/gorm"
)

type About struct {
	gorm.Model
	Title       string
	Description string
	CreatedBy   uint
	Creator     auth.User `gorm:"foreignKey:CreatedBy"`
}

type Career struct {
	gorm.Model
	Title        string
	Description  string
	DepartmentID uint
	Department   auth.Department `gorm:"foreignKey:DepartmentID"`
	Type         string
	Address      string
	CreatedBy    uint
	creator      auth.User `gorm:"foreignKey:CreatedBy"`
}
type Booking struct {
	gorm.Model
	Name         string
	Address      string
	Phone        string
	DepartmentId uint
	Department   auth.Department `gorm:"foreignKey:DepartmentID"`
	Date         string
	Symptoms     string
}
