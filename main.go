package main

import (
	"log"
	"os"

	"github.com/aflahahamed/ecommerce/controllers"
	"github.com/aflahahamed/ecommerce/database"
	"github.com/aflahahamed/ecommerce/routes"
	"github.com/gin-gonic/gin"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8000"
	}
	if os.Getenv("SECRET_KEY") == "" {
		log.Fatal("SECRET_KEY is required")
	}
	client := database.DBSet()
	app := controllers.NewApplication(database.ProductData(client, "Product"), database.UserData(client, "Users"))

	router := gin.Default()
	if err := app.EnsureIndexes(); err != nil {
		log.Fatal(err)
	}
	routes.UserRoutes(router, app)
	log.Fatal(router.Run(":" + port))
}
