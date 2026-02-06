package main

import (
	"go-gin-gorm-crud-practice/api/controllers"
	"go-gin-gorm-crud-practice/api/middleware"
	"go-gin-gorm-crud-practice/db/initializers"
	"go-gin-gorm-crud-practice/internal/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	db := initializers.InitDB()
	db.AutoMigrate(&models.User{})

	r := gin.Default()
	r.GET("/", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})
	r.POST("/sign_up", controllers.SignUp)
	r.POST("/sign_in", controllers.SignIn)

	auth := r.Group("/").Use(middleware.AuthMiddleware())
	auth.GET("/users/:id", controllers.GetUser)
	auth.POST("/users/:id", controllers.UpdateUser)
	auth.DELETE("/users/:id", controllers.DeleteUser)

	r.Run()
}
