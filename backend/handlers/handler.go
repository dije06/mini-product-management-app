package handlers

import (
	"mini-product-management-app/models"
	"mini-product-management-app/repository"
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"
)

func GetAllProduct(c echo.Context) error {
	result := repository.GetAllProduct()
	if len(result) == 0 {
		return c.JSON(http.StatusOK, "Belum ada produk")
	}
	return c.JSON(http.StatusOK, result)
}

func GetProductDetail(c echo.Context) error {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, nil)
	}
	result := repository.GetProductDetail(id)
	if result == (models.Product{}) {
		return c.JSON(http.StatusInternalServerError, "Produk tidak ditemukan")
	}
	return c.JSON(http.StatusOK, result)
}

func AddProduct(c echo.Context) error {
	var product models.Product
	err := c.Bind(&product)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, "Internal Server Error")
	}
	if product.Name == "" {
		return c.JSON(http.StatusInternalServerError, "Nama wajib diisi")
	}
	if product.Price < 0 {
		return c.JSON(http.StatusInternalServerError, "Harga harus di atas 0")
	}
	if product.Stock < 0 {
		return c.JSON(http.StatusInternalServerError, "Stok harus di atas 0")
	}
	result := repository.AddProduct(product)
	if result == (models.Product{}) {
		return c.JSON(http.StatusInternalServerError, "Produk gagal ditambahkan")
	}
	return c.JSON(http.StatusCreated, result)
}

func UpdateProduct(c echo.Context) error {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, nil)
	}
	var product models.Product
	err = c.Bind(&product)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, nil)
	}
	if product.Name == "" {
		return c.JSON(http.StatusInternalServerError, "Nama wajib diisi")
	}
	if product.Price < 0 {
		return c.JSON(http.StatusInternalServerError, "Harga harus di atas 0")
	}
	if product.Stock < 0 {
		return c.JSON(http.StatusInternalServerError, "Stok harus di atas 0")
	}
	result := repository.UpdateProduct(id, product)
	if result == (models.Product{}) {
		return c.JSON(http.StatusInternalServerError, "Produk tidak ditemukan")
	}
	return c.JSON(http.StatusCreated, result)
}

func DeleteProduct(c echo.Context) error {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, nil)
	}
	result := repository.DeleteProduct(id)
	if result != true {
		return c.JSON(http.StatusInternalServerError, nil)
	}
	return c.JSON(http.StatusNoContent, result)
}
