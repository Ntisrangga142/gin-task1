package main

import (
	"errors"
	"net/http"
	"regexp"

	"github.com/gin-gonic/gin"
)

type User struct {
	Email string `json:"email" binding:"required,email"`
	Pass  string `json:"pass"  binding:"required"`
}

var users = []User{}

type Response struct {
	Message string
	Rute    string
}

func ValidatePassword(pass string) error {
	upper := regexp.MustCompile(`[A-Z]`)
	lower := regexp.MustCompile(`[a-z]`)
	symbol := regexp.MustCompile(`[^a-zA-Z0-9]`)

	if !upper.MatchString(pass) {
		return errors.New("password harus mengandung huruf besar")
	}
	if !lower.MatchString(pass) {
		return errors.New("password harus mengandung huruf kecil")
	}
	if !symbol.MatchString(pass) {
		return errors.New("password harus mengandung simbol")
	}

	return nil
}

func IndexOf(slice []User, email string, pass string) int {
	for i, v := range slice {
		if v.Email == email && v.Pass == pass {
			return i
		}
	}
	return -1
}

func IndexOfEmail(slice []User, email string) int {
	for i, v := range slice {
		if v.Email == email {
			return i
		}
	}
	return -1
}

func main() {
	r := gin.Default()

	r.GET("/list", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{"status": "success", "users": users})
	})

	r.POST("/login", func(ctx *gin.Context) {
		var input User
		if err := ctx.ShouldBindJSON(&input); err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		if err := ValidatePassword(input.Pass); err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		if index := IndexOf(users, input.Email, input.Pass); index == -1 {
			ctx.JSON(http.StatusNotFound, gin.H{"error": errors.New("data not found")})
			return
		}

		ctx.JSON(http.StatusCreated, gin.H{"status": "success", "isLogin": true})
	})

	r.POST("/register", func(ctx *gin.Context) {
		var input User
		if err := ctx.ShouldBindJSON(&input); err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		if err := ValidatePassword(input.Pass); err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		if index := IndexOfEmail(users, input.Email); index != -1 {
			ctx.JSON(http.StatusNotFound, gin.H{"error": errors.New("data exist")})
			return
		}

		users = append(users, input)

		ctx.JSON(http.StatusCreated, gin.H{"status": "success", "user": input})
	})

	r.NoRoute(func(ctx *gin.Context) {
		ctx.JSON(404, Response{Message: "Rute Salah", Rute: "Rute tidak ditemukan"})
	})

	r.Run("localhost:8080")
}
