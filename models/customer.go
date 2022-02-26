package models

import "github.com/jinzhu/gorm"

type Customer struct {
	gorm.Model
	Name string `json:"name"`
	FirstName string `gorm:"column:firstname" json:"firstName"`
	LastName  string `gorm:"column:lastname" json:"lastName"`
	Email     string `gorm:"column:email" json:"email"`
	Pass string `json:"password"`
	LoggedIn  bool   `gorm:"column:loggedin" json:"loggedin"`
	Orders []Order `json:"orders"`
}



func (Customer) TableName() string {
	return "customers"
}