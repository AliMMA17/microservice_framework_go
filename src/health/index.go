package health

import "github.com/gin-gonic/gin"

func RegisterHealthRoutes(r *gin.Engine) {
    healthGroup := r.Group("/health")
    {
        healthGroup.GET("/", func(c *gin.Context) {
            c.JSON(200, gin.H{"message": "Health root endpoint"})
        })

        healthGroup.GET("/check", func(c *gin.Context) {
            c.JSON(200, gin.H{"status": "ok"})
        })
    }
}
