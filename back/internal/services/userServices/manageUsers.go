package userservices

import (
	"fmt"

	"github.com/walugembeabdulkareem/hospital/internal/constants/statuses"
	"github.com/walugembeabdulkareem/hospital/internal/constants/tittles"
	"github.com/walugembeabdulkareem/hospital/internal/dto/authdto"
	"github.com/walugembeabdulkareem/hospital/internal/dto/roleCheckDto"
	"github.com/walugembeabdulkareem/hospital/internal/models/auth"
	"github.com/walugembeabdulkareem/hospital/internal/repository/user"
	"github.com/walugembeabdulkareem/hospital/internal/utilits/helpers/check"
	"github.com/walugembeabdulkareem/hospital/internal/utilits/helpers/mapping"
	"github.com/walugembeabdulkareem/hospital/internal/utilits/password"
	"github.com/walugembeabdulkareem/hospital/internal/utilits/token"
)

type UserSInterface interface {
	AddNewUser(input authdto.CreateUserDto) error
	AdminRegisterNewUser(UserId uint, input authdto.CreateUserDto) error
	LoginUser(input authdto.LoginUserDto) (string, authdto.UserResponseDto, error)
	GetAUser(userID uint, requestedID uint) (authdto.UserResponseDto, error)
	GetAllUsers(userID uint, filter authdto.UserFilterDto) ([]authdto.UserResponseDto, error)
}
type UserService struct {
	repo       user.UserRInterface
	roleRepo   user.RoleRInterface
	departRepo user.DepartmentRInterface
}

// /constructor
func NewUserSConstructor(repo user.UserRInterface, roleRepo user.RoleRInterface, departRepo user.DepartmentRInterface) UserSInterface {
	return &UserService{
		repo:       repo,
		roleRepo:   roleRepo,
		departRepo: departRepo,
	}
}
func (s *UserService) AddNewUser(input authdto.CreateUserDto) error {
	//confirm password
	if input.Password != input.ConfirmPassword {
		return fmt.Errorf("passwords don't match")
	}
	//hashpassword
	Hashed, err := password.HashMyPassword(input.Password)
	if err != nil {
		return err
	}
	input.Password = Hashed
	//check if user status provided is among the provided lists
	if !check.IsValidUserStatus(input.Status) {
		return fmt.Errorf("invalid user status entered")
	}

	input.Status = statuses.ActiveUser
	userRole, err := s.roleRepo.FindRoleByName(string(tittles.UserRole))
	if err != nil {
		return err
	}
	input.RoleID = userRole.ID
	department, err := s.departRepo.FindDepartmentByName("store")
	if err != nil {
		return err
	}
	//assign default department to normal users ->store dept
	input.DepartmentId = department.ID

	//map dto to model

	response := auth.User{
		Name:         input.Name,
		Email:        input.Email,
		Password:     input.Password,
		RoleID:       input.RoleID,
		DepartmentID: input.DepartmentId,
		Status:       string(input.Status),
	}
	return s.repo.CreateNewUser(&response)
}
func (s *UserService) LoginUser(input authdto.LoginUserDto) (string, authdto.UserResponseDto, error) {
	//get user by email
	user, err := s.repo.FindUserByEmail(input.Email)
	if err != nil {
		return "", authdto.UserResponseDto{}, fmt.Errorf("invalid credentials (email/password)")
	}
	//compare submitted password to stored password
	if err := password.ConfirmMyPassword(user.Password, input.Password); !err {
		return "", authdto.UserResponseDto{}, fmt.Errorf("invalid user email/password")
	}
	if user.Role.Name == "" {
		return "", authdto.UserResponseDto{}, fmt.Errorf("empty user role")
	}
	//check if user role name submited is right
	if !check.IsValidUserRoleName(tittles.RoleNameTitles(user.Role.Name)) {
		return "", authdto.UserResponseDto{}, fmt.Errorf("invalid user role provided")
	}
	//create token
	token, err := token.GenerateToken(user.ID, user.Role.Name)
	if err != nil {
		return "", authdto.UserResponseDto{}, fmt.Errorf("invalid or empty user token")
	}
	//map dto to models
	response := authdto.UserResponseDto{
		ID:             user.ID,
		Name:           user.Name,
		RoleName:       user.Role.Name,
		DepartmentName: user.Department.Name,
		Email:          user.Email,
		Status:         user.Status,
	}
	return token, response, nil
}
func (s *UserService) GetAUser(userID uint, requestedID uint) (authdto.UserResponseDto, error) {
	if requestedID == 0 {
		return authdto.UserResponseDto{}, fmt.Errorf("invalid or empty requested user id")
	}
	//get user id
	user, err := s.repo.FindUserByID(userID)
	if err != nil {
		return authdto.UserResponseDto{}, err
	}
	//target user to be seen
	requstedUser, err := s.repo.FindUserByID(requestedID)
	if err != nil {
		return authdto.UserResponseDto{}, err
	}
	//restrict user roles
	switch user.Role.Name {
	case string(tittles.SuperAdminRole):

	case string(tittles.AdminRole):
		//ensure admin only sees users in his departments
		if user.DepartmentID != requstedUser.DepartmentID {
			return authdto.UserResponseDto{}, fmt.Errorf("you can only see a user's info in your department")
		}
	default:
		if user.ID != requstedUser.ID {
			return authdto.UserResponseDto{}, fmt.Errorf("you can only see you profile")
		}
	}

	///map dto to model
	response := authdto.UserResponseDto{
		ID:             requstedUser.ID,
		Name:           requstedUser.Name,
		Email:          requstedUser.Email,
		DepartmentName: requstedUser.Department.Name,
		RoleName:       requstedUser.Role.Name,
	}
	return response, nil
}
func (s *UserService) GetAllUsers(userID uint, filter authdto.UserFilterDto) ([]authdto.UserResponseDto, error) {
	//get logged in user
	user, err := s.repo.FindUserByID(userID)
	if err != nil {
		return []authdto.UserResponseDto{}, err
	}
	//check user role
	switch user.Role.Name {
	case string(tittles.SuperAdminRole):
		users, err := s.repo.GetSearchUsers(filter, nil) //nill is for department id since this role can access users
		if err != nil {
			return []authdto.UserResponseDto{}, err
		}

		return mapping.MapUserToDto(users), nil
	case string(tittles.AdminRole):
		users, err := s.repo.GetSearchUsers(filter, &user.DepartmentID)
		if err != nil {
			return []authdto.UserResponseDto{}, err
		}

		return mapping.MapUserToDto(users), nil
	default:
		return []authdto.UserResponseDto{}, fmt.Errorf("unAuthorized Access")
	}
}
func (s *UserService) AdminRegisterNewUser(UserId uint, input authdto.CreateUserDto) error {
	if input.Password != input.ConfirmPassword {
		return fmt.Errorf("passwords dont match")
	}
	//hashpassword
	passwd, err := password.HashMyPassword(input.Password)
	if err != nil {
		return err
	}
	input.Password = passwd
	//check if selected statuses exists in the list
	if !check.IsValidUserStatus(input.Status) {
		return fmt.Errorf("invalid user status")
	}

	//get user id
	user, err := s.repo.FindUserByID(UserId)
	if err != nil {
		return err
	}
	//check if user role is allowed to create a user
	if !check.HasPermission(user.Role.Name, roleCheckDto.CreateUsers) {
		return fmt.Errorf("you do not have the required permissions to create a new user")
	}
	//restrict where allowed roles can create the different roles
	if user.Role.Name != string(tittles.SuperAdminRole) {

		if input.DepartmentId != user.DepartmentID {
			return fmt.Errorf("you can only create a new user to your department")
		}
	}
	//verify roles being submitted
	if input.RoleID == 0 {

		defaultRole, err := s.roleRepo.FindRoleByName(string(tittles.UserRole))
		if err != nil {
			return err
		}
		input.RoleID = defaultRole.ID

	} else {
		fmt.Printf("Received RoleID: %d\n", input.RoleID)
		role, err := s.roleRepo.FindRoleByID(input.RoleID)
		if err != nil {
			return err
		}
		fmt.Printf("Role fetched from DB: %+v\n", role)
		if !check.IsValidUserRoleName(tittles.RoleNameTitles(role.Name)) {
			return fmt.Errorf("invalid user role provided")
		}
	}

	//map dto to model
	response := auth.User{
		Name:         input.Name,
		Email:        input.Email,
		Password:     input.Password,
		RoleID:       input.RoleID,
		DepartmentID: input.DepartmentId,
		Status:       string(input.Status),
	}
	fmt.Printf("submited role id %d", input.RoleID)
	return s.repo.CreateNewUser(&response)
}
