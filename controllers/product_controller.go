package controllers

import (
	"errors"
	"gin-rest-api-1/config"
	"gin-rest-api-1/models"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func GetProducts(c *gin.Context) {
	var products []models.Product
	
	config.DB.Find(&products)

	c.JSON(http.StatusOK, products)
}

func GetProduct(c *gin.Context) {
	id := c.Param("id")
	var product models.Product

	if err := config.DB.First(&product, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Product not found"})
		return
	}

	c.JSON(http.StatusOK, product)
}

func CreateProduct(c *gin.Context) {
	var input models.Product

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	err := config.DB.Transaction(func(trx *gorm.DB) error {
		var existing models.Product
		var user models.User

		if err := trx.Where("id = ?", input.UserID).First(&user).Error; err != nil {
			return errors.New("User not found")
		}

		if err := trx.Where("name = ?", input.Name).First(&existing).Error; err == nil {
			return errors.New("Product already available")
		}

		if err := trx.Create(&input).Error; err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, input)
}

func UpdateProduct(c *gin.Context) {
	id := c.Param("id")
	var product models.Product

	if err := config.DB.First(&product, id).Error; err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	if err := c.ShouldBindJSON(&product); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	err := config.DB.Transaction(func(trx *gorm.DB) error {
		if err := trx.Save(&product).Error; err != nil {
			return err
		}
		return nil
	})

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, product)
}

func DeleteProduct(c *gin.Context) {
	id := c.Param("id")
	var product models.Product

	config.DB.Delete(&product, id)

	c.JSON(http.StatusOK, gin.H{"message": "Deleted"})
}