package user

import (
	"errors"
	"fmt"

	"github.com/walugembeabdulkareem/hospital/internal/models/auth"
	"gorm.io/gorm"
)

type RoleRInterface interface {
	CreateNewRole(input auth.Role) error
	FindRoleByName(name string) (auth.Role, error)
	FindRoleByID(id uint) (auth.Role, error)
	FindAllRoles() ([]auth.Role, error)
}

type RoleRepository struct {
	Db *gorm.DB
}

// constructor function
func NewRoleRConstructor(Db *gorm.DB) RoleRInterface {
	return &RoleRepository{
		Db: Db,
	}
}
func (r *RoleRepository) CreateNewRole(input auth.Role) error {
	//check if Role Name already exist in records
	_, exist := r.FindRoleByName(input.Name)
	if exist == nil {
		return fmt.Errorf("role Name:(%s) is already register", input.Name)
	}
	if !errors.Is(exist, gorm.ErrRecordNotFound) {
		return exist
	}
	//else save to db
	err := r.Db.Create(&input).Error
	if err != nil {
		fmt.Printf("Create role error:(%s)", err)
		return err
	}
	return nil
}
func (r *RoleRepository) FindRoleByName(name string) (auth.Role, error) {
	var role auth.Role
	err := r.Db.Preload("Creator").Where("name=?", name).First(&role).Error
	return role, err

}
func (r *RoleRepository) FindRoleByID(id uint) (auth.Role, error) {
	var role auth.Role
	err := r.Db.Preload("Creator").First(&role, id).Error
	return role, err

}
func (r *RoleRepository) FindAllRoles() ([]auth.Role, error) {
	var roles []auth.Role
	err := r.Db.Preload("Creator").Find(&roles).Error
	return roles, err
}
