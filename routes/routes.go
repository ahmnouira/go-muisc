package routes

import (
	"go-music/handlers"

	"github.com/gin-gonic/gin"
)

func RunAPIWithHandler(address string, h handlers.HandlerInterface) error {
	// get gin`s default engine
	r := gin.Default()

	// get products
	r.GET("/products", h.GetProducts)

	// get promos
	r.GET("/promos", h.GetPromos)

	userGroup := r.Group("/user")
	{
		userGroup.POST("/:id/signout", h.SignOut)
		userGroup.GET("/:id/orders", h.GetOrders)
	}

	usersGroup := r.Group("/users")
	{
		usersGroup.POST("/charge", h.Charge)
		usersGroup.POST("", h.AddUser)
		usersGroup.POST("signin", h.SignIn)
	}
	return r.Run(address)
}



func RunAPI(address string) error {
	h, err := handlers.NewHandler()
	if err != nil {
		return err
	}
	return RunAPIWithHandler(address, h)
}