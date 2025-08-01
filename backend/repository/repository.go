package repository

import (
	"mini-product-management-app/models"
)

var Products []models.Product
var lastID int = 1

func GetAllProduct() []models.Product {
	return Products
}

func GetProductDetail(id int) models.Product {
	if Products[id-1] == (models.Product{}) {
		return models.Product{}
	}
	return Products[id-1]
}

func AddProduct(product models.Product) models.Product {
	product.ID = lastID
	Products = append(Products, product)
	lastID++
	return product
}

func UpdateProduct(id int, product models.Product) models.Product {
	product.ID = id
	Products[id-1] = product
	return Products[id-1]
}

func DeleteProduct(id int) bool {
	if len(Products) > 1 {
		ProductsBefore := Products[:id-2]
		ProductsAfter := Products[id-2:]
		Products = append(ProductsBefore, ProductsAfter...)
	} else {
		Products = []models.Product{}
	}

	return true
}
