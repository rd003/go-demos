package main

import (
	"example.com/gin-crud/config"
	"example.com/gin-crud/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	config.InitDB()

	r := gin.Default()
	routes.Register(r)

	r.Run(":8080")
}
