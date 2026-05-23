package handlers

import (
	"ecommerce/backend/database"
	"ecommerce/backend/models"

	"github.com/gofiber/fiber/v2"
)

func CreateProduct(c *fiber.Ctx) error {
	var product models.Product

	c.BodyParser(&product)

	database.DB.Create(&product)

	return c.JSON(product)
}

func GetProduct(c *fiber.Ctx) error {
	var products []models.Product

	database.DB.Find(&products)

	return c.JSON(products)
}

func UpdateProduct(c *fiber.Ctx) error {
	id := c.Params("id")

	var product models.Product

	database.DB.First(&product, id)

	c.BodyParser(&product)

	database.DB.Save(&product)

	return c.JSON(product)
}

func DeleteProduct(c *fiber.Ctx) error {
	id := c.Params("id")

	database.DB.Delete(&models.Product{}, id)

	return c.JSON("deleted")
}
