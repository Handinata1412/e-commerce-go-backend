package model

import "time"

type Cart struct {
	ID        string
	UserID    string
	ProductID string
	Size      string
	Quantity  int
	CreatedAt time.Time
	UpdatedAt time.Time
}
