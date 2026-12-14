package handlers

import (
	"Day10/configs"
	"Day10/models"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

// List all users
func GetUsers(c *gin.Context) {
	var users []models.User
	if err := configs.DB.Order("id asc").Find(&users).Error; err != nil {
		c.String(http.StatusInternalServerError, "Error fetching users")
		return
	}

	c.HTML(http.StatusOK, "users.html", gin.H{
		"title":      "Users",
		"users":      users,
		"activePage": "users",
		"username":   c.GetString("username"),
	})
}

func CreateUser(c *gin.Context) {
	username := strings.TrimSpace(c.PostForm("username"))
	password := c.PostForm("password")
	email := strings.TrimSpace(c.PostForm("email"))
	isActiveStr := c.PostForm("is_active")

	if username == "" || password == "" || email == "" {
		c.HTML(http.StatusBadRequest, "create.html", gin.H{
			"error":      "Username, email, and password are required.",
			"activePage": "users",
			"username":   c.GetString("username"),
		})
		return
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		c.HTML(http.StatusInternalServerError, "create.html", gin.H{
			"error":      "Failed to process password.",
			"activePage": "users",
			"username":   c.GetString("username"),
		})
		return
	}

	isActive, _ := strconv.ParseBool(isActiveStr)

	user := models.User{
		Username: username,
		Password: string(hashedPassword),
		Email:    email,
		IsActive: isActive,
	}

	if err := configs.DB.Create(&user).Error; err != nil {
		c.HTML(http.StatusInternalServerError, "create.html", gin.H{
			"error":      "Could not create user: " + err.Error(),
			"activePage": "users",
			"username":   c.GetString("username"),
		})
		return
	}

	c.Redirect(http.StatusSeeOther, "/admin/users")
}

func EditUserForm(c *gin.Context) {
	id := c.Param("id")
	var user models.User
	if err := configs.DB.First(&user, id).Error; err != nil {
		c.String(http.StatusNotFound, "User not found")
		return
	}

	c.HTML(http.StatusOK, "edituser.html", gin.H{
		"user":       user,
		"activePage": "users",
		"username":   c.GetString("username"),
	})
}

func UpdateUser(c *gin.Context) {
	id := c.Param("id")

	var user models.User
	if err := configs.DB.First(&user, id).Error; err != nil {
		c.String(http.StatusNotFound, "User not found")
		return
	}

	username := strings.TrimSpace(c.PostForm("username"))
	email := strings.TrimSpace(c.PostForm("email"))
	isActive := c.PostForm("is_active") == "true"
	newPassword := c.PostForm("password")

	if username == "" || email == "" {
		c.HTML(http.StatusBadRequest, "edituser.html", gin.H{
			"user":       user,
			"error":      "Username and email are required.",
			"activePage": "users",
			"username":   c.GetString("username"),
		})
		return
	}

	user.Username = username
	user.Email = email
	user.IsActive = isActive

	if newPassword != "" {
		hashed, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
		if err != nil {
			c.HTML(http.StatusInternalServerError, "edituser.html", gin.H{
				"user":       user,
				"error":      "Failed to update password.",
				"activePage": "users",
				"username":   c.GetString("username"),
			})
			return
		}
		user.Password = string(hashed)
	}

	configs.DB.Save(&user)
	c.Redirect(http.StatusFound, "/admin/users")
}

func DeleteUser(c *gin.Context) {
	id := c.Param("id")

	if err := configs.DB.Delete(&models.User{}, id).Error; err != nil {
		c.String(http.StatusInternalServerError, "Failed to delete user")
		return
	}

	c.Redirect(http.StatusFound, "/admin/users")
}

func CreateUsers(c *gin.Context) {
	c.HTML(http.StatusOK, "create.html", gin.H{
		"activePage": "users",
		"username":   c.GetString("username"),
	})
}

func GetUsersAPI(c *gin.Context) {
	var users []models.User
	if err := configs.DB.Find(&users).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"users": users,
	})
}

func DeleteUserAPI(c *gin.Context) {
	id := c.Param("id")

	// Try to find the user
	var user models.User
	if err := configs.DB.First(&user, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	// Delete user
	if err := configs.DB.Delete(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete user"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "User deleted successfully",
		"user_id": id,
	})
}
