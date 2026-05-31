package model

import "time"

type Order struct {
	ID            string
	UserID        string
	Amount        float64
	PaymentMethod string
	PaymentStatus string
	Status        string
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

type OrderItem struct {
	ID        string
	OrderID   string
	ProductID string
	Size      string
	Quantity  int
	Price     float64
	CreatedAt time.Time
}

type OrderAddress struct {
	ID        string
	OrderID   string
	FirstName string
	LastName  string
	Phone     string
	Street    string
	City      string
	State     string
	ZipCode   string
	Country   string
	CreatedAt time.Time
}
