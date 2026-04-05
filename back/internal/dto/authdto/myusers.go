package authdto

import "github.com/walugembeabdulkareem/hospital/internal/constants/statuses"

type CreateUserDto struct {
	Name            string                `json:"name" binding:"required"`
	Email           string                `json:"email" binding:"required,email"`
	Password        string                `json:"password" binding:"required,min=4"`
	DepartmentId    uint                  `json:"department_id"`
	RoleID          uint                  `json:"role_id"`
	Status          statuses.UserStatuses `json:"status" binding:"required"`
	ConfirmPassword string                `json:"confirm_password" binding:"required,min=4"`
}
type UserResponseDto struct {
	ID             uint   `json:"id"`
	Name           string `json:"name"`
	Email          string `json:"email"`
	DepartmentName string `json:"department_name"`
	RoleName       string `json:"role_name"`
	Status         string
}
type LoginUserDto struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}
type UserFilterDto struct {
	Name   string
	Email  string
	Status string
}
type CreateDepartmentDto struct {
	Name      string `json:"name" binding:"required"`
	CreatedBy uint
	Creator   string `json:"creator"`
}
type DepartmentResponseDto struct {
	ID      uint   `json:"id"`
	Name    string `json:"name"`
	Creator string `json:"creator"`
}
type CreateRoleDto struct {
	Name string `json:"name" binding:"required"`
}
type RoleResponse struct {
	ID      uint   `json:"id"`
	Name    string `json:"name"`
	Creator string `json:"creator"`
}
