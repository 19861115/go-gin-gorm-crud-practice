package controllers

import (
	"context"
	"go-gin-gorm-crud-practice/db/initializers"
	"go-gin-gorm-crud-practice/internal/helpers"
	"go-gin-gorm-crud-practice/internal/models"
	"net/http"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func SignUp(c *gin.Context) {
	var user models.User

	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	user.Password = string(hashedPassword)

	db := initializers.InitDB()
	ctx := context.Background()
	if err := gorm.G[models.User](db).Create(ctx, &user); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	token, err := helpers.GenerateToken(user.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"user": user, "token": token})
}

func SignIn(c *gin.Context) {
	var credentials struct {
		Email    string `binding:"required"`
		Password string `binding:"required"`
	}

	if err := c.ShouldBindJSON(&credentials); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	db := initializers.InitDB()
	ctx := context.Background()
	if user, err := gorm.G[models.User](db).Where("Email = ?", credentials.Email).First(ctx); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	} else {
		if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(credentials.Password)); err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
			return
		}

		token, err := helpers.GenerateToken(user.ID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"user": user, "token": token})
	}
}

func GetUser(c *gin.Context) {
	id := c.Param("id")
	db := initializers.InitDB()
	ctx := context.Background()
	if user, err := gorm.G[models.User](db).Where("id = ?", id).First(ctx); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	} else {
		c.JSON(http.StatusOK, gin.H{"user": user})
	}
}

func UpdateUser(c *gin.Context) {
	id := c.Param("id")
	db := initializers.InitDB()
	ctx := context.Background()
	if user, err := gorm.G[models.User](db).Where("id = ?", id).First(ctx); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	} else {
		var userInput struct {
			Name     string `binding:"required"`
			Email    string `binding:"required"`
			Password string `binding:"required"`
		}

		if err := c.ShouldBindJSON(&userInput); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		user.Name = userInput.Name
		user.Email = userInput.Email
		user.Password = string(hashedPassword)

		db.Save(&user)
		c.JSON(http.StatusOK, gin.H{"user": user})
	}
}

func DeleteUser(c *gin.Context) {
	id := c.Param("id")
	db := initializers.InitDB()
	ctx := context.Background()
	if _, err := gorm.G[models.User](db).Where("id = ?", id).Delete(ctx); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	} else {
		c.Status(http.StatusOK)
	}
}
