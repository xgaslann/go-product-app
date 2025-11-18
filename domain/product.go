package domain

import "time"

type Product struct {
	Id        int64
	Name      string
	Price     float32
	Discount  float32
	Store     string
	CreatedAt time.Time
}
