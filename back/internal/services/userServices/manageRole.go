package userservices

import (
	"fmt"

	"github.com/walugembeabdulkareem/hospital/internal/constants/tittles"
	"github.com/walugembeabdulkareem/hospital/internal/dto/authdto"
	"github.com/walugembeabdulkareem/hospital/internal/models/auth"
	"github.com/walugembeabdulkareem/hospital/internal/repository/user"
	"github.com/walugembeabdulkareem/hospital/internal/utilits/helpers/check"
)

type RoleSInterface interface {
	CreateNewRole(userID uint, input authdto.CreateRoleDto) error
	GetAllRoles(userID uint) ([]authdto.RoleResponse, error)
	GetARole(userID, roleID uint) (authdto.RoleResponse, error)
}
type RoleService struct {
	repo     user.RoleRInterface
	userRepo user.UserRInterface
}

func NewRoleSConstructor(repo user.RoleRInterface, userRepo user.UserRInterface) RoleSInterface {
	return &RoleService{
		repo:     repo,
		userRepo: userRepo,
	}
}
func (s *RoleService) CreateNewRole(userID uint, input authdto.CreateRoleDto) error {
	//get user id
	user, err := s.userRepo.FindUserByID(userID)
	if err != nil {
		return err
	}
	///restrict other users from creating a role
	if user.Role.Name != string(tittles.SuperAdminRole) {
		return fmt.Errorf("you can't perform this action")
	}
	//confirm role being submitted
	//check if the role to be added exists
	if !check.IsAmongTheRoles(tittles.RoleNameTitles(input.Name)) {
		return fmt.Errorf("wrong role input")
	}
	//map dto to model
	response := auth.Role{
		Name:      input.Name,
		CreatedBy: userID,
	}
	//call service
	return s.repo.CreateNewRole(response)
}
func (s *RoleService) GetAllRoles(userID uint) ([]authdto.RoleResponse, error) {
	//get user id
	user, err := s.userRepo.FindUserByID(userID)
	if err != nil {
		return []authdto.RoleResponse{}, err
	}
	if user.Role.Name != string(tittles.SuperAdminRole) && user.Role.Name != string(tittles.AdminRole) {
		return []authdto.RoleResponse{}, fmt.Errorf("you don't have access to this resource")
	}
	//call service
	roles, err := s.repo.FindAllRoles()
	if err != nil {
		return []authdto.RoleResponse{}, err
	}

	response := []authdto.RoleResponse{}
	for _, u := range roles {
		creatorName := ""
		if u.Creator != nil {
			creatorName = u.Creator.Name
		}
		response = append(response, authdto.RoleResponse{
			Name:    u.Name,
			ID:      u.ID,
			Creator: creatorName,
		})
	}
	return response, nil

}
func (s *RoleService) GetARole(userID, roleID uint) (authdto.RoleResponse, error) {
	//get auth user
	_, err := s.userRepo.FindUserByID(userID)
	if err != nil {
		return authdto.RoleResponse{}, err
	}
	///get requested role
	role, err := s.repo.FindRoleByID(roleID)
	if err != nil {
		return authdto.RoleResponse{}, err
	}
	creatorName := ""
	if role.Creator != nil {
		creatorName = role.Creator.Name
	}
	//map dto to model
	response := authdto.RoleResponse{
		Name:    role.Name,
		ID:      roleID,
		Creator: creatorName,
	}
	return response, nil

}
