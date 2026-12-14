package routes

import (
	"Day10/handlers"
	"Day10/middlewares"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine) {
	// Public Storefront & API
	r.GET("/", handlers.ShowProductsPage)
	r.GET("/products/latest", handlers.GetLatestProducts)
	r.GET("/products/available", handlers.GetAvailableProducts)
	r.GET("/products", handlers.ShowProductsPage)
	r.GET("/products/export", handlers.ExportProducts)

	// Interactive Storytelling Practice Lab
	r.GET("/practice", handlers.PracticeLab)

	// Auth
	r.GET("/login", handlers.ShowLogin)
	r.POST("/login", handlers.Login)
	r.GET("/admin/login", handlers.ShowLogin)
	r.POST("/admin/login", handlers.Login)
	r.GET("/logout", handlers.Logout)
	r.POST("/logout", handlers.Logout)

	// test Postman API
	r.PUT("/api/users/:id", handlers.UpdateUserAPI)
	r.GET("/api/users", handlers.GetUsersAPI)
	r.GET("/api/products", handlers.GetProductsAPI)
	r.DELETE("/api/users/delete/:id", handlers.DeleteUserAPI)

	// Admin API (protected)
	admin := r.Group("/admin", middlewares.AuthMiddleware())
	{
		// TODO: add CRUD users & products, export endpoint

		admin.GET("/dashboard", handlers.AdminDashboard)
		admin.GET("/products/export", handlers.ExportProducts)

		// User CRUD
		admin.GET("/users", handlers.GetUsers)
		admin.GET("/users/create", handlers.CreateUsers)
		admin.POST("/add-users", handlers.CreateUser)
		admin.GET("/users/edit/:id", handlers.EditUserForm)
		admin.POST("/users/update/:id", handlers.UpdateUser)
		admin.POST("/users/delete/:id", handlers.DeleteUser)

		// Product CRUD
		admin.GET("/products", handlers.GetProducts)
		admin.POST("/add-products", handlers.CreateProducts)
		admin.GET("/products/create", handlers.CreateProduct)
		admin.GET("/products/edit/:id", handlers.EditProductForm)
		admin.POST("/products/update/:id", handlers.UpdateProduct)
		// 💡 Form HTML browser hanya support method POST/GET, sehingga POST dibutuhkan agar tombol delete di web browser bekerja:
		admin.POST("/products/delete/:id", handlers.DeleteProduct)
		// Tetap sediakan DELETE untuk request dari API client (Postman/Mobile):
		admin.DELETE("/products/delete/:id", handlers.DeleteProduct)
	}
}
