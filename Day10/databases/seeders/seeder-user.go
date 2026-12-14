package seeders

import (
	"Day10/configs"
	"Day10/models"
	"log"

	"golang.org/x/crypto/bcrypt"
)

// helper to hash password
func hashPassword(password string) string {
	hashed, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(hashed)
}

func SeedUsers() {
	var count int64
	configs.DB.Model(&models.User{}).Count(&count)
	if count > 0 {
		log.Println("Users already exist, skipping seeding.")
		return
	}

	users := []models.User{
		{Username: "admin", Password: hashPassword("admin123"), Email: "admin@example.com", IsActive: true},
		{Username: "johndoe", Password: hashPassword("password123"), Email: "john@example.com", IsActive: true},
		{Username: "janedoe", Password: hashPassword("mypassword"), Email: "jane@example.com", IsActive: false},
	}

	if err := configs.DB.Create(&users).Error; err != nil {
		log.Fatalf("failed seeding users: %v", err)
	}

	log.Println("Seeded users successfully")
}
