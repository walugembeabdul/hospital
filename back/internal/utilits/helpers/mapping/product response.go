package mapping

import (
	"github.com/walugembeabdulkareem/hospital/internal/dto/productDto"
	"github.com/walugembeabdulkareem/hospital/internal/models/departments"
)

func MapProductDtoToModel(product departments.Product) productDto.ProductResponse {
	response := productDto.ProductResponse{
		Name:        product.Name,
		ID:          product.ID,
		Creator:     product.Creator.Name,
		Description: product.Description,
		Status:      product.Status,
		Category:    product.Category.Name,
		ExpiredDate: product.ExpiryDate,
		Formulation: product.Formulation,
		Strength:    product.Strength,
	}
	return response
}

//func MapProductsNodelToDto(products []departments.Product)[]productDto.ProductResponse{
//	response:=[]productDto.ProductResponse{}
//	for _,p:=range products{
//		response=append(response,MapProductDtoToModel(p))
//	}
//	return response
//}
