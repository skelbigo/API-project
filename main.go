package main

import (
	"APICourseProject/db"
	"APICourseProject/routes"
	"github.com/gin-gonic/gin"
)

func main() {
	db.InitDB()
	server := gin.Default()

	routes.RegisterRoutes(server)

	server.Run("localhost:8080")
}
