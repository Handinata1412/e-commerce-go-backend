package dto

import "time"

type CreateProductRequest struct {
	Name        string   `json:"name" binding:"required"`
	Description string   `json:"description" binding:"required"`
	Price       float64  `json:"price" binding:"required"`
	Category    string   `json:"category" binding:"required"`
	SubCategory string   `json:"sub_category" binding:"required"`
	Bestseller  bool     `json:"bestseller" binding:"required"`
	Stock       int      `json:"stock" binding:"required"`
	Sizes       []string `json:"sizes" binding:"required"`
	Images      []string `json:"images" binding:"required"`
}
type UpdateProductRequest struct {
	Name        string   `json:"name" binding:"required"`
	Description string   `json:"description" binding:"required"`
	Price       float64  `json:"price" binding:"required"`
	Category    string   `json:"category" binding:"required"`
	SubCategory string   `json:"sub_category" binding:"required"`
	Bestseller  bool     `json:"bestseller" binding:"required"`
	Stock       int      `json:"stock" binding:"required"`
	Sizes       []string `json:"sizes" binding:"required"`
	Images      []string `json:"images" binding:"required"`
}

type ImageResponse struct {
	ImageURL string `json:"image_url"`
	Position int    `json:"position"`
}

type GetProductResponse struct {
	ID          string          `json:"id"`
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Price       float64         `json:"price"`
	Category    string          `json:"category"`
	SubCategory string          `json:"sub_category"`
	Bestseller  bool            `json:"bestseller"`
	Stock       int             `json:"stock"`
	Sizes       []string        `json:"sizes"`
	Images      []ImageResponse `json:"images"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
}

type ProductFilter struct {
	Name        string
	Category    string
	SubCategory string
	Bestseller  *bool
}
