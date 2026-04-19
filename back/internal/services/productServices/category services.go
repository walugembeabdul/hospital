package productServices

import (
	"fmt"

	"github.com/walugembeabdulkareem/hospital/internal/dto/productDto"
	"github.com/walugembeabdulkareem/hospital/internal/dto/roleCheckDto"
	"github.com/walugembeabdulkareem/hospital/internal/models/departments"
	"github.com/walugembeabdulkareem/hospital/internal/repository/productRepository"
	"github.com/walugembeabdulkareem/hospital/internal/repository/user"
	"github.com/walugembeabdulkareem/hospital/internal/utilits/helpers/check"
)

type CategorySInterface interface {
	AddNewCategory(userId uint, input productDto.CreateProductCategoryDto) error
	GetAllProductCategory(userid uint) ([]productDto.CategoryResponseDto, error)
	GetCategoryDetails(userid uint, categoryID uint) (productDto.CategoryResponseDto, error)
}
type CategoryService struct {
	repo    productRepository.CategoryRInterface
	useRepo user.UserRInterface
}

func NewCategorySConstructor(repo productRepository.CategoryRInterface, useRepo user.UserRInterface) CategorySInterface {
	return &CategoryService{
		repo:    repo,
		useRepo: useRepo,
	}
}
func (s *CategoryService) AddNewCategory(userId uint, input productDto.CreateProductCategoryDto) error {

	//validate user
	user, err := s.useRepo.FindUserByID(userId)
	if err != nil {
		return fmt.Errorf("please you must be logged in")
	}
	//validate role authorization
	if !check.HasPermission(user.Role.Name, roleCheckDto.CreateProductRoles) {
		return fmt.Errorf("hello user:(%s) with role (%s) you can't perform this action ", user.Name, user.Role.Name)
	}
	//map dto to model
	response := departments.Category{
		Name:        input.Name,
		Description: input.Description,
		CreatedBy:   userId,
	}
	//call the service
	return s.repo.CreateNewCategory(response)
}
func (s *CategoryService) GetAllProductCategory(userid uint) ([]productDto.CategoryResponseDto, error) {
	//validate user
	_, err := s.useRepo.FindUserByID(userid)
	if err != nil {
		return []productDto.CategoryResponseDto{}, fmt.Errorf("please log in")
	}
	//call repository
	categories, err := s.repo.FindAllCategories()
	if err != nil {
		return nil, fmt.Errorf("no categories")
	}

	//map dto to model
	response := []productDto.CategoryResponseDto{}
	for _, c := range categories {
		response = append(response, productDto.CategoryResponseDto{
			Name:        c.Name,
			Description: c.Description,
			Creator:     c.Creator.Name,
			ID:          c.ID,
		})
	}
	return response, nil
}
func (s *CategoryService) GetCategoryDetails(userid uint, categoryID uint) (productDto.CategoryResponseDto, error) {
	//validate user logins
	_, err := s.useRepo.FindUserByID(userid)
	if err != nil {
		return productDto.CategoryResponseDto{}, err
	}
	//get requested category id
	category, err := s.repo.FindCategoryById(categoryID)
	if err != nil {
		return productDto.CategoryResponseDto{}, fmt.Errorf("invalid or empty requested category with id:%d", categoryID)
	}
	//map dto to model
	response := productDto.CategoryResponseDto{
		Name:        category.Name,
		Description: category.Description,
		Creator:     category.Creator.Name,
		ID:          category.ID,
	}
	return response, nil
}
