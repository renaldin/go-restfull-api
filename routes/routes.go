package routes

import (
	"gin-rest-api-1/controllers"
	"gin-rest-api-1/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine) {
	api := r.Group("/api")

	// auth
	api.POST("/register", controllers.Register)
	api.POST("/login", controllers.Login)

	// protected route
	protected := r.Group("/api")
	protected.Use(middleware.AuthMiddleware())

	// user
	protected.GET("/users", controllers.GetUsers)
	protected.GET("/users/:id", controllers.GetUser)
	protected.POST("/users", controllers.CreateUser)
	protected.PUT("/users/:id", controllers.UpdateUser)
	protected.DELETE("/users/:id", controllers.DeleteUser)

	// product
	protected.GET("/products", controllers.GetProducts)
	protected.GET("/product/:id", controllers.GetProduct)
	protected.POST("/product", controllers.CreateProduct)
	protected.PUT("/product/:id", controllers.UpdateProduct)
	protected.DELETE("/product/:id", controllers.DeleteProduct)
}