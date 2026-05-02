package main

import (
	"gin-rest-api-1/config"
	"gin-rest-api-1/models"
	"gin-rest-api-1/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	config.ConnectDB()

	// auto migrate
	config.DB.AutoMigrate(&models.User{})
	config.DB.AutoMigrate(&models.Product{})

	routes.SetupRoutes(r)

	r.Run(":8001")
}
