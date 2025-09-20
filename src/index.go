package src

import (
    "github.com/gin-gonic/gin"

    "microservice/src/test"
    "microservice/src/health"
)

func RegisterRoutes(r *gin.Engine) {
    // include routes from sub-packages
    test.RegisterTestRoutes(r)
    health.RegisterHealthRoutes(r)
}
