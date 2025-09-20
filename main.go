package main

import (
    "github.com/gin-gonic/gin"

    "microservice/src" // import our src package which includes routes
)

func main() {
    r := gin.Default()

    // include routes from src package
    src.RegisterRoutes(r)

    r.GET("/", func(c *gin.Context) {
        c.JSON(200, gin.H{"name": "your-service", "ok": true})
    })

    r.Run(":8080")
}
