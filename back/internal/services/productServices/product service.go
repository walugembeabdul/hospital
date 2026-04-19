package productServices

import (
	"fmt"

	"github.com/walugembeabdulkareem/hospital/internal/constants/tittles"
	"github.com/walugembeabdulkareem/hospital/internal/dto/productDto"
	"github.com/walugembeabdulkareem/hospital/internal/dto/roleCheckDto"
	"github.com/walugembeabdulkareem/hospital/internal/models/departments"
	"github.com/walugembeabdulkareem/hospital/internal/repository/productRepository"
	"github.com/walugembeabdulkareem/hospital/internal/repository/user"
	"github.com/walugembeabdulkareem/hospital/internal/utilits/helpers/check"
	"github.com/walugembeabdulkareem/hospital/internal/utilits/helpers/mapping"
)

type ProductSInterface interface {
	AddNewProduct(userId uint, input productDto.CreateProduct) error
	GetProductByID(userId, requestedProduct uint) (productDto.ProductResponse, error)
	GetAllProducts(userID uint) ([]productDto.ProductResponse, error)
}
type ProductService struct {
	repo         productRepository.ProductRInterface
	userRepo     user.UserRInterface
	categoryRepo productRepository.CategoryRInterface
}

func NewProductSConstructor(repo productRepository.ProductRInterface, useRepo user.UserRInterface,
	categoryRepo productRepository.CategoryRInterface) ProductSInterface {
	return &ProductService{
		repo:         repo,
		userRepo:     useRepo,
		categoryRepo: categoryRepo,
	}
}

func (s *ProductService) AddNewProduct(userId uint, input productDto.CreateProduct) error {
	//validate user logins
	user, err := s.userRepo.FindUserByID(userId)
	if err != nil {
		return fmt.Errorf("you need to be logged in")
	}
	//validate user authorization
	if !check.HasPermission(user.Role.Name, roleCheckDto.CreateProductRoles) {
		return fmt.Errorf("hello user:(%s) with role:%s..you can't perform this action ", user.Name, user.Role.Name)
	}
	category, err := s.categoryRepo.FindCategoryById(input.CategoryId)
	if err != nil {
		return fmt.Errorf("no record for this category")
	}
	if user.Role.Name != string(tittles.SuperAdminRole) {

		if category.Creator.DepartmentID != user.DepartmentID {
			return fmt.Errorf("you can't assign products outside your department")
		}
	}
	//check product status provided
	if !check.IsValidProductStatus(input.Status) {
		return fmt.Errorf("invalid product status selected")
	}
	if category.ID == 0 {
		return fmt.Errorf("invalid category selected")
	}
	//map dto to model
	response := departments.Product{
		Name:        input.Name,
		CategoryID:  input.CategoryId,
		Status:      string(input.Status),
		CreatedByID: userId,
		Formulation: input.Formulation,
		Description: input.Description,
		Price:       input.Price,
		Strength:    input.Strength,
		Stock:       input.Stock,
		ExpiryDate:  input.ExpiredDate,
	}
	return s.repo.CreateNewProduct(response)
}

func (s *ProductService) GetProductByID(userId, requestedProduct uint) (productDto.ProductResponse, error) {
	///validate user login
	user, err := s.userRepo.FindUserByID(userId)
	if err != nil {
		return productDto.ProductResponse{}, err
	}
	//get requested product
	product, err := s.repo.FindProductByID(requestedProduct)
	if err != nil {
		return productDto.ProductResponse{}, err
	}
	if user.Role.Name != string(tittles.SuperAdminRole) {
		if product.Creator.DepartmentID != user.DepartmentID {
			return productDto.ProductResponse{}, fmt.Errorf("you can't access products beyond your department")
		}
	}
	return mapping.MapProductDtoToModel(product), nil
}
func (s *ProductService) GetAllProducts(userID uint) ([]productDto.ProductResponse, error) {
	///validate user login
	user, er := s.userRepo.FindUserByID(userID)
	if er != nil {
		return []productDto.ProductResponse{}, er
	}
	var products []departments.Product
	var err error
	//restrict access
	if user.Role.Name == string(tittles.SuperAdminRole) {
		products, err = s.repo.FindAllProducts()

	} else {
		products, err = s.repo.FindAllProductsInDepartment(user.DepartmentID)
	}
	if err != nil {
		return []productDto.ProductResponse{}, err
	}
	response := []productDto.ProductResponse{}
	for _, p := range products {
		response = append(response, mapping.MapProductDtoToModel(p))
	}
	return response, nil
}
