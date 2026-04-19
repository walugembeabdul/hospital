package productRepository

import (
	"errors"
	"fmt"

	"github.com/walugembeabdulkareem/hospital/internal/models/departments"
	"gorm.io/gorm"
)

type ProductRInterface interface {
	CreateNewProduct(input departments.Product) error
	FindAllProducts() ([]departments.Product, error)
	FindProductByID(id uint) (departments.Product, error)
	FindProductByName(name string) (departments.Product, error)
	FindAllProductsInDepartment(departmentId uint) ([]departments.Product, error)
}
type ProductRepository struct {
	db *gorm.DB
}

func NewProductRConstructor(db *gorm.DB) ProductRInterface {
	return &ProductRepository{
		db: db,
	}
}
func (r *ProductRepository) CreateNewProduct(input departments.Product) error {
	//check if product name already exists in the records
	_, exist := r.FindProductByName(input.Name)
	if exist == nil {
		return fmt.Errorf("product already:(%s) exists in the records", input.Name)
	}
	if !errors.Is(exist, gorm.ErrRecordNotFound) {
		return exist
	}
	return r.db.Create(&input).Error
}
func (r *ProductRepository) FindAllProducts() ([]departments.Product, error) {
	var products []departments.Product
	err := r.db.Preload("Creator").Preload("Category").Find(&products).Error
	return products, err

}
func (r *ProductRepository) FindProductByID(id uint) (departments.Product, error) {
	var product departments.Product
	err := r.db.Preload("Creator").Preload("Category").First(&product, id).Error
	return product, err

}
func (r *ProductRepository) FindProductByName(name string) (departments.Product, error) {
	var product departments.Product
	err := r.db.Preload("Creator").Preload("Category").Where("name =?", name).First(&product).Error
	return product, err
}
func (r *ProductRepository) FindAllProductsInDepartment(departmentId uint) ([]departments.Product, error) {
	var products []departments.Product
	userQuery := r.db.Table("users").Select("id").Where("department_id=?", departmentId)

	//main query
	err := r.db.Table("products").Where("created_by IN (?)", userQuery).Preload("Creator").Preload("Category").Find(&products).Error
	return products, err
}
