package handlers

import (
	"Day10/configs"
	"Day10/middlewares"
	"Day10/models"
	"net/http"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

func Login(c *gin.Context) {
	username := c.PostForm("username")
	password := c.PostForm("password")

	var user models.User
	if err := configs.DB.Where("username = ?", username).First(&user).Error; err != nil {
		c.HTML(http.StatusUnauthorized, "login.html", gin.H{
			"error":    "Invalid username or password.",
			"username": username,
		})
		return
	}

	if !user.IsActive {
		c.HTML(http.StatusForbidden, "login.html", gin.H{
			"error":    "This account is currently inactive. Contact an administrator.",
			"username": username,
		})
		return
	}

	// Compare hashed password
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		c.HTML(http.StatusUnauthorized, "login.html", gin.H{
			"error":    "Invalid username or password.",
			"username": username,
		})
		return
	}

	token, err := middlewares.GenerateToken(username)
	if err != nil {
		c.HTML(http.StatusInternalServerError, "login.html", gin.H{
			"error":    "Could not create a session. Please try again.",
			"username": username,
		})
		return
	}

	// Save token into cookie (HTTP-only so JS can't access it)
	c.SetCookie("token", token, 3600*24, "/", "", false, true)

	// Redirect to dashboard
	c.Redirect(http.StatusFound, "/admin/dashboard")
}

func ShowLogin(c *gin.Context) {
	c.HTML(http.StatusOK, "login.html", gin.H{})
}

func Logout(c *gin.Context) {
	c.SetCookie("token", "", -1, "/", "", false, true)
	c.Redirect(http.StatusFound, "/login")
}
