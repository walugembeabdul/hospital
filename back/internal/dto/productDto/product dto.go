package productDto

import (
	"time"

	"github.com/walugembeabdulkareem/hospital/internal/constants/statuses"
)

type CreateProductCategoryDto struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description" binding:"required"`
}
type CategoryResponseDto struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	ID          uint   `json:"id"`
	Creator     string `json:"creator"`
}
type CreateProduct struct {
	Name        string    `json:"name" binding:"required"`
	CategoryId  uint      `json:"category_id" binding:"required"`
	ExpiredDate time.Time `json:"expired_date" binding:"required"`
	Strength    string    `json:"strength" binding:"required"`
	Formulation string    `json:"formulation" binding:"required"`
	Description string    `json:"description" binding:"required"`
	Status      statuses.ProductStatuses
	Price       int
	Stock       int `json:"stock" binding:"required"`
}
type ProductResponse struct {
	ID          uint      `json:"id"`
	Name        string    `json:"name"`
	Category    string    `json:"category"`
	ExpiredDate time.Time `json:"expired_date"`
	Strength    string    `json:"strength"`
	Formulation string    `json:"formulation"`
	Description string    `json:"description"`
	Creator     string    `json:"creator"`
	Status      string    `json:"status"`
}
