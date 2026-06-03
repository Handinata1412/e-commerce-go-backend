package handler

import (
	"ecommerce-app/internal/dto"
	"ecommerce-app/internal/service"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type ProductHandler struct {
	service service.ProductService
}

func NewProductHandler(service service.ProductService) *ProductHandler {
	return &ProductHandler{service: service}
}

func (h *ProductHandler) CreateProduct(ctx *gin.Context) {
	var req dto.CreateProductRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "Invalid request body"})
		return
	}

	if err := h.service.CreateProduct(ctx.Request.Context(), &req); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create product: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{"message": "Product created successfully"})
}

func (h *ProductHandler) GetProducts(ctx *gin.Context) {
	filter := &dto.ProductFilter{
		Name:        ctx.Query("name"),
		Category:    ctx.Query("category"),
		SubCategory: ctx.Query("sub_category"),
	}

	if bestseller := ctx.Query("bestseller"); bestseller != "" {
		val := bestseller == "true"
		filter.Bestseller = &val
	}

	products, err := h.service.GetProducts(ctx.Request.Context(), filter)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch products: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, products)

}

func (h *ProductHandler) GetProductByID(ctx *gin.Context) {
	productId := ctx.Param("id")

	product, err := h.service.GetProductByID(ctx.Request.Context(), productId)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch product: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, product)
}

func (h *ProductHandler) UpdateProduct(ctx *gin.Context) {
	productId := ctx.Param("id")

	if _, err := uuid.Parse(productId); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid product ID format"})
		return
	}

	var req dto.UpdateProductRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "Invalid request body"})
		return
	}

	if err := h.service.UpdateProduct(ctx.Request.Context(), productId, &req); err != nil {
		if err.Error() == "Product not found" {
			ctx.JSON(http.StatusNotFound, gin.H{"error": "Product not found"})
			return
		}

		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update product: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Product updated successfully"})
}
