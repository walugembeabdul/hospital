package userservices

import (
	"fmt"

	"github.com/walugembeabdulkareem/hospital/internal/constants/tittles"
	"github.com/walugembeabdulkareem/hospital/internal/dto/authdto"
	"github.com/walugembeabdulkareem/hospital/internal/models/auth"
	"github.com/walugembeabdulkareem/hospital/internal/repository/user"
)

type DepartmentSInterface interface {
	AddNewDepartment(input authdto.CreateDepartmentDto, userId uint) error
	GetAllDepartments(userId uint) ([]authdto.DepartmentResponseDto, error)
	GetADepartment(userId, requestedID uint) (authdto.DepartmentResponseDto, error)
}
type DepartmentService struct {
	repo    user.DepartmentRInterface
	useRepo user.UserRInterface
}

func NewDepartmentSConstructor(repo user.DepartmentRInterface, useRepo user.UserRInterface) DepartmentSInterface {
	return &DepartmentService{
		repo:    repo,
		useRepo: useRepo,
	}
}
func (s *DepartmentService) AddNewDepartment(input authdto.CreateDepartmentDto, userId uint) error {
	//get logged in user
	user, err := s.useRepo.FindUserByID(userId)
	if err != nil {
		return fmt.Errorf("invalid user id...unauthorized access")
	}
	//restrict user role
	if user.Role.Name != string(tittles.SuperAdminRole) {
		return fmt.Errorf("you dont have access to this resource")
	}
	///map dto to model
	department := auth.Department{
		Name:      input.Name,
		CreatedBy: userId,
	}
	return s.repo.CreateNewDepartment(department)

}
func (s *DepartmentService) GetAllDepartments(userId uint) ([]authdto.DepartmentResponseDto, error) {
	//get user id
	_, err := s.useRepo.FindUserByID(userId)
	if err != nil {
		return []authdto.DepartmentResponseDto{}, err
	}
	//call the repository
	departments, err := s.repo.FindAllDepartments()
	if err != nil {
		return []authdto.DepartmentResponseDto{}, err
	}
	response := []authdto.DepartmentResponseDto{}
	for _, d := range departments {
		creatorName := "unknown"
		if d.Creator != nil {
			creatorName = d.Creator.Name
		}
		response = append(response, authdto.DepartmentResponseDto{
			ID:      d.ID,
			Name:    d.Name,
			Creator: creatorName,
		})
	}
	return response, nil
}
func (s *DepartmentService) GetADepartment(userId, requestedID uint) (authdto.DepartmentResponseDto, error) {
	//get a user id
	user, err := s.useRepo.FindUserByID(userId)
	if err != nil {
		return authdto.DepartmentResponseDto{}, err
	}
	//target department
	department, err := s.repo.FindDepartmentByID(requestedID)
	if err != nil {
		return authdto.DepartmentResponseDto{}, err
	}
	//restrict access
	if user.Role.Name != string(tittles.SuperAdminRole) {
		if user.DepartmentID != department.ID {
			return authdto.DepartmentResponseDto{}, fmt.Errorf("you can only view your department's details")
		}
	}
	creatorName:=""
	if department.Creator !=nil{
		creatorName=department.Creator.Name
	}
	//map dto to model
	response := authdto.DepartmentResponseDto{

		ID:      department.ID,
		Name:    department.Name,
		Creator: creatorName,
	}
	return response, nil
}
