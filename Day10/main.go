package main

import (
	"Day10/configs"
	"Day10/databases"
	"Day10/databases/seeders"

	"fmt"
	"html/template"
	"math"
	"strings"

	"Day10/routes"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func formatIDR(amount float64) string {
	rounded := int64(math.Round(amount))
	negative := rounded < 0
	if negative {
		rounded = -rounded
	}
	s := fmt.Sprintf("%d", rounded)
	n := len(s)
	if n <= 3 {
		if negative {
			return "-Rp " + s
		}
		return "Rp " + s
	}
	var parts []string
	rem := n % 3
	if rem > 0 {
		parts = append(parts, s[:rem])
	}
	for i := rem; i < n; i += 3 {
		parts = append(parts, s[i:i+3])
	}
	result := "Rp " + strings.Join(parts, ".")
	if negative {
		return "-" + result
	}
	return result
}

func main() {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("Terjadi Kesalahan:", r)
		}
	}()

	// validasi env
	if err := godotenv.Load(); err != nil {
		panic(fmt.Sprintf("No .env file found: %s", err.Error()))
	}

	// koneksi ke db
	configs.SetupMySQL()

	// automigrate
	databases.AutoMigrate()

	// seeder
	seeders.SeedProducts()
	seeders.SeedUsers()

	// router
	r := gin.Default()

	// Register custom template functions BEFORE LoadHTMLGlob
	r.SetFuncMap(template.FuncMap{
		"add":       func(a, b int) int { return a + b },
		"formatIDR": formatIDR,
		"formatID":  func(id uint) string { return fmt.Sprintf("%03d", id) },
	})

	// load HTML templates from views folder
	r.LoadHTMLGlob("views/*")

	// serve static files (CSS, JS, images)
	r.Static("/static", "./static")

	routes.SetupRoutes(r)

	r.Run()
}
