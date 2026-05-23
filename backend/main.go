package main

import (
	"ecommerce/backend/database"
	"ecommerce/backend/models"
)

func main() {
	database.ConnectDB()

	database.DB.AutoMigrate(
		&models.User{},
		&models.Product{},
	)
}
