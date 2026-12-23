package main

import (
	"fmt"
	"log"

	"cvwo-forum/database"

	"github.com/gin-gonic/gin"
)

func main() {

	// Template code to get gin running 
	router := gin.Default()
	router.GET("/", func(c *gin.Context) {
		c.String(200, "Hello from Go")
	})

	// Get connection pool
	pool, err := database.Connect()

	if err != nil {
		log.Fatal(err)
	}

	// Test connection
	fmt.Println("Connected Successfully :D")

	// Shuts down database connection pool when main finishes
	defer pool.Close()

	router.Run(":8000")
}
