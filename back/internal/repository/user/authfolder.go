package user

import (
	"errors"
	"fmt"

	"github.com/walugembeabdulkareem/hospital/internal/dto/authdto"
	"github.com/walugembeabdulkareem/hospital/internal/models/auth"
	"gorm.io/gorm"
)

type UserRInterface interface {
	CreateNewUser(input *auth.User) error

	FindUserByEmail(email string) (auth.User, error)
	FindUserByID(id uint) (auth.User, error)
	FindAllUsers() ([]auth.User, error)
	GetAllUsersByDeptID(deptId uint) ([]auth.User, error)
	GetSearchUsers(filter authdto.UserFilterDto, deptId *uint) ([]auth.User, error)
}

type UserRepository struct {
	Db *gorm.DB
}

// constructor function
func NewUserRConstructor(Db *gorm.DB) UserRInterface {
	return &UserRepository{
		Db: Db,
	}
}
func (r *UserRepository) CreateNewUser(input *auth.User) error {
	//check if user email already exist in records
	_, exist := r.FindUserByEmail(input.Email)
	if exist == nil {
		return fmt.Errorf("User Email:(%s) is already register", input.Email)
	}
	if !errors.Is(exist, gorm.ErrRecordNotFound) {
		return exist
	}
	//else save to db
	return r.Db.Create(&input).Error

}
func (r *UserRepository) FindUserByEmail(email string) (auth.User, error) {
	var user auth.User
	err := r.Db.Preload("Department").Preload("Role").Where("email=?", email).First(&user).Error
	return user, err

}
func (r *UserRepository) FindUserByID(id uint) (auth.User, error) {
	var user auth.User
	err := r.Db.Preload("Department").Preload("Role").First(&user, id).Error
	return user, err

}
func (r *UserRepository) FindAllUsers() ([]auth.User, error) {
	var users []auth.User
	err := r.Db.Preload("Department").Preload("Role").Find(&users).Error
	return users, err
}
func (r *UserRepository) GetAllUsersByDeptID(deptId uint) ([]auth.User, error) {
	var users []auth.User
	err := r.Db.Preload("Department").Preload("Role").Where("department_id=?", deptId).Find(&users).Error
	return users, err
}
func (r *UserRepository) GetSearchUsers(filter authdto.UserFilterDto, deptId *uint) ([]auth.User, error) {
	//get users
	var users []auth.User
	query := r.Db.Model(&auth.User{}).Preload("Role").Preload("Department")

	if filter.Name != "" {
		query = query.Where("name LIKE ? OR email LIKE ?", "%"+filter.Name+"%", "%"+filter.Email+"%")
	}
	if filter.Email != "" {
		query = query.Where("email LIKE ? OR name LIkE ?", "%"+filter.Email+"%", "%+filter.Name+")
	}
	if filter.Status != "" {
		query = query.Where("status=?", filter.Status)
	}
	if deptId != nil {
		query = query.Where("department_id=?", *deptId)
	}
	err := query.Find(&users).Error
	return users, err
}
