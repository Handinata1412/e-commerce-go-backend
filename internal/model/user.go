package model

import "time"

type User struct {
	ID        string
	FirstName string
	LastName  string
	Email     string
	Phone     string
	Password  string
	Role      string
	CreatedAt time.Time
	UpdatedAt time.Time
}
