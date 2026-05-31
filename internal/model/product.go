package model

import "time"

type Product struct {
	ID          string
	Name        string
	Description string
	Price       float64
	Category    string
	SubCategory string
	Bestseller  bool
	Stock       int
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type ProductSize struct {
	ID        string
	ProductID string
	Size      string
	CreatedAt time.Time
}

type ProductImage struct {
	ID        string
	ProductID string
	ImageURL  string
	Position  int
	CreatedAt time.Time
}
