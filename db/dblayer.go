package db

import (
	"errors"
	"go-music/models"

	"github.com/jinzhu/gorm"
	_ "github.com/lib/pq"
)

type DBLayer interface {
	GetAllProducts() ([]models.Product, error)
	GetPromos()([]models.Product, error)
	GetCustomerByName(string, string)(models.Customer, error)
	GetCustomerByID(int)(models.Customer, error)
	GetProduct(int)(models.Product, error)
	AddUser(models.Customer)(models.Customer, error)
	SignInUser(models.Customer)(models.Customer, error)
	SignOutUserById(int) error
	GetCustomerOrdersById(int)([]models.Order, error)
}

type DBORM struct {
	*gorm.DB
}

func NewORM(dbname, con string) (*DBORM, error) {
	db, err := gorm.Open(dbname, con)
	return &DBORM{
		DB: db,
	}, err
}

func (db *DBORM) GetAllProducts() (products []models.Product, err error) {
	return products, db.Find(&products).Error
}

func (db *DBORM) GetPromos() (prodcuts []models.Product, err error) {
	return prodcuts, db.Where("promotion IS NOT NULL").Find(&prodcuts).Error
}

func (db *DBORM) GetCustomerByName(firstname string, lastname string) (customer models.Customer, err error) {
	return customer, db.Where(&models.Customer{
		FirstName: firstname,
		LastName: lastname,
	}).Find(&customer).Error
}


func (db *DBORM) GetCustomerByID(id int) (customer models.Customer, err error) {
	return customer, db.First(&customer, id).Error
}



func (db *DBORM) GetProduct(id int) (product models.Product, err error) {
	return product, db.First(&product, id).Error
}



func (db *DBORM) AddUser(customer models.Customer) (models.Customer, error) {
	hashPassword(&customer.Pass)
	customer.LoggedIn = true
	return customer, db.Create(&customer).Error
}


func (db * DBORM) SignInUser(email, pass string) (customer models.Customer, err error) {
	// verify the password
	if !checkPassword(pass) {
		return customer, errors.New("Invalid password")
	}

	// Obtain a *gorn.DB object representing our customer`row 
	result := db.Table("Customers").Where(&models.Customer{Email: email})
	// update the loggedin field
	err  = result.Update("loggedin", 1).Error
	if err != nil {
		return customer, err
	}
	// retuen the new customer row, 
	return customer, result.Find(&customer).Error
}