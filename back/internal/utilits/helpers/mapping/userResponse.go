package mapping

import (
	"github.com/walugembeabdulkareem/hospital/internal/dto/authdto"
	"github.com/walugembeabdulkareem/hospital/internal/models/auth"
)

func MapUserToDto(user []auth.User) []authdto.UserResponseDto {
	response := []authdto.UserResponseDto{}
	for _, u := range user {
		response = append(response, authdto.UserResponseDto{
			Name:           u.Name,
			Email:          u.Email,
			Status:         u.Status,
			ID:             u.ID,
			RoleName:       u.Role.Name,
			DepartmentName: u.Department.Name,
		})
	}
	return response
}
