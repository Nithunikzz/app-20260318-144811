# Simplified Go Backend
package main
import (
    "database/sql"
    "encoding/json"
    "log"
    "net/http"

    "github.com/gin-gonic/gin"
    "gorm.io/driver/postgres"
    "gorm.io/gorm"
)
func main() {
    router := gin.Default()
    // DB Setup and API Routes
    router.GET("/todos", getTodos)
    log.Fatal(router.Run(":8080"))
}
func getTodos(c *gin.Context) {
    // Mock Data for Demonstration
    todos := []Todo{{1, "Buy Milk"}, {2, "Walk Dog"}}
    c.JSON(200, todos)
}