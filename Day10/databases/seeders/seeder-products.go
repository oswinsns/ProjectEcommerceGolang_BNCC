package seeders

import (
	"Day10/configs"
	"Day10/models"
	"log"
)

func SeedProducts() {
	var count int64
	configs.DB.Model(&models.Product{}).Count(&count)
	if count > 0 {
		log.Println("Products already exist, skipping seeding.")
		return
	}

	products := []models.Product{
		{Name: "Wireless Headphones", Stock: 25, Price: 299000, ImageURL: "/static/istockphoto-1412240771-612x612.jpg"},
		{Name: "Smartphone Pro", Stock: 12, Price: 8999000, ImageURL: "/static/download.jpeg"},
		{Name: "Gaming Laptop", Stock: 5, Price: 15500000, ImageURL: "/static/istockphoto-1399174861-612x612.jpg"},
		{Name: "Wireless Mouse", Stock: 45, Price: 150000, ImageURL: "/static/download (1).jpeg"},
		{Name: "Mechanical Keyboard", Stock: 18, Price: 750000, ImageURL: "/static/download (2).jpeg"},
	}

	if err := configs.DB.Create(&products).Error; err != nil {
		log.Fatalf("failed seeding products: %v", err)
	}

	log.Println("Seeded products successfully")
}

// Insert only if DB is empty
// var count int64
// configs.DB.Model(&models.Product{}).Count(&count)
// if count == 0 {
// 	if err := configs.DB.Create(&products).Error; err != nil {
// 		log.Fatalf("failed seeding products: %v", err)
// 	}
// 	log.Println("Seeded products successfully 🚀")
// } else {
// 	log.Println("Products already exist, skipping seeding.")
// }
