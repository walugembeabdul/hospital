package user

import (
	"errors"
	"fmt"

	"github.com/walugembeabdulkareem/hospital/internal/models/auth"
	"gorm.io/gorm"
)

type DepartmentRInterface interface {
	CreateNewDepartment(input auth.Department) error
	FindDepartmentByName(Name string) (auth.Department, error)
	FindDepartmentByID(id uint) (auth.Department, error)
	FindAllDepartments() ([]auth.Department, error)
}

type DepartmentRepository struct {
	Db *gorm.DB
}

// constructor function
func NewDepartmentRConstructor(Db *gorm.DB) DepartmentRInterface {
	return &DepartmentRepository{
		Db: Db,
	}
}
func (r *DepartmentRepository) CreateNewDepartment(input auth.Department) error {
	//check if Department Name already exist in records
	_, exist := r.FindDepartmentByName(input.Name)
	if exist == nil {
		return fmt.Errorf("Department Name:(%s) is already register", input.Name)
	}
	if !errors.Is(exist, gorm.ErrRecordNotFound) {
		return exist
	}
	//else save to db
	return r.Db.Create(&input).Error

}
func (r *DepartmentRepository) FindDepartmentByName(Name string) (auth.Department, error) {
	var department auth.Department
	err := r.Db.Preload("Creator").Where("Name=?", Name).First(&department).Error
	return department, err

}
func (r *DepartmentRepository) FindDepartmentByID(id uint) (auth.Department, error) {
	var department auth.Department
	err := r.Db.Preload("Creator").First(&department, id).Error
	return department, err

}
func (r *DepartmentRepository) FindAllDepartments() ([]auth.Department, error) {
	var departments []auth.Department
	err := r.Db.Preload("Creator").Find(&departments).Error
	return departments, err
}
