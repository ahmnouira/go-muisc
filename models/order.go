package models

import (
	"time"

	"github.com/jinzhu/gorm"
)

type Order struct {
	gorm.Model
	Product
	Customer
	CustomerID   int       `gorm:"column:customer_id"`
	ProductID    int        `gorm:"column:product_id"`
	Price        float64   `gorm:"column:price" json:"sell_price"`
	PurcahseDate time.Time `gorm:"column:purchase_date" json:"purchase_data"`
}


func(Order) TableName() string {
	return "orders"
}