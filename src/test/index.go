package test

import "github.com/gin-gonic/gin"

func RegisterTestRoutes(r *gin.Engine) {
    testGroup := r.Group("/test") // prefix like FastAPI
    {
        testGroup.GET("/", func(c *gin.Context) {
            c.JSON(200, gin.H{"message": "Test root endpoint"})
        })

        testGroup.GET("/hello", func(c *gin.Context) {
            c.JSON(200, gin.H{"message": "Hello from test"})
        })
    }
}
