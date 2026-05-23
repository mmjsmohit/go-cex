package controllers

import (
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/mmjsmohit/go-cex-backend/database"
	"github.com/mmjsmohit/go-cex-backend/models"
	"golang.org/x/crypto/bcrypt"
)

func CreateUser(c *gin.Context) {
	var user models.User

	// Step 1: Bind the incoming JSON to the 'user' struct
	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	passwordString := user.Password

	hashedBytes, hashErr := bcrypt.GenerateFromPassword([]byte(passwordString), bcrypt.DefaultCost)

	if hashErr != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": hashErr.Error(),
		})
	}

	user.Password = string(hashedBytes)

	// Step 2: Use GORM to save the user to the database
	err := database.Client.Create(&user).Error

	// Step 3: Return the created user as JSON
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "User has been created successfully!",
	})
}

func SignIn(c *gin.Context) {
	var credentials struct {
		Username string `json:"username" binding:"required"`
		Password string `json:"password" binding:"required"`
	}

	if err := c.ShouldBindJSON(&credentials); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	var user models.User
	userFetchErr := database.Client.Where("username = ?", credentials.Username).First(&user).Error

	if userFetchErr != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "User with given username not found!",
		})
		return
	}

	// Compare the supplied password with password in DB
	passwordCompareErr := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(credentials.Password))

	if passwordCompareErr != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Wrong password supplied",
		})
		return
	}

	// Finally supply the user with the JWT
	jwtKey := []byte(os.Getenv("JWT_SECRET"))
	fmt.Println(string(jwtKey))
	claims := jwt.MapClaims{
		"userId":   user.ID,
		"username": user.Username,
		"exp":      time.Now().Add(24 * time.Hour).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	fmt.Println(token)
	tokenString, err := token.SignedString(jwtKey)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to generate token, " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"token": tokenString,
	})
}

func GetMe(c *gin.Context) {
	userId, exists := c.Get("userId")

	fmt.Println(userId, exists)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "You are not authorized to access this resource",
		})
		return
	}

	// Fetch the user from the DB
	var user models.User

	userFetchErr := database.Client.Where("id = ?", userId).First(&user).Error

	if userFetchErr != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Given user not found",
		})
		return

	}

	c.JSON(http.StatusOK, gin.H{
		"user": user,
	})
}
