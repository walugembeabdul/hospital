package productRepository

import (
	"errors"
	"fmt"

	"github.com/walugembeabdulkareem/hospital/internal/models/departments"
	"gorm.io/gorm"
)

type CategoryRInterface interface {
	CreateNewCategory(input departments.Category) error
	FindCategoryByName(name string) (departments.Category, error)
	FindCategoryById(id uint) (departments.Category, error)
	FindAllCategories() ([]departments.Category, error)
}
type CategoryRepository struct {
	db *gorm.DB
}

func NewCategoryRConstructor(db *gorm.DB) CategoryRInterface {
	return &CategoryRepository{
		db: db,
	}
}
func (r *CategoryRepository) CreateNewCategory(input departments.Category) error {
	_, exist := r.FindCategoryByName(input.Name)
	if exist == nil {
		return fmt.Errorf("category %s already  exists im the list", input.Name)
	}
	if !errors.Is(exist, gorm.ErrRecordNotFound) {
		return exist
	}
	//create category
	return r.db.Create(&input).Error
}
func (r *CategoryRepository) FindCategoryByName(name string) (departments.Category, error) {
	var category departments.Category
	err := r.db.Preload("Creator").Where("name =?", name).First(category).Error
	return category, err

}

func (r *CategoryRepository) FindCategoryById(id uint) (departments.Category, error) {
	var category departments.Category
	err := r.db.Preload("Creator").First(&category, id).Error
	return category, err
}
func (r *CategoryRepository) FindAllCategories() ([]departments.Category, error) {
	var categories []departments.Category
	err := r.db.Preload("Creator").Find(&categories).Error
	return categories, err
}
