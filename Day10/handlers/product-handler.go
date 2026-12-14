package handlers

import (
	"Day10/configs"
	"Day10/models"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

const maxProductImageSize = 5 << 20 // 5 MB

var allowedImageExts = map[string]bool{
	".jpg":  true,
	".jpeg": true,
	".png":  true,
	".webp": true,
	".gif":  true,
}

func saveUploadedProductImage(c *gin.Context) (string, error) {
	file, err := c.FormFile("image")
	if err != nil {
		if errors.Is(err, http.ErrMissingFile) {
			return "", nil
		}
		return "", fmt.Errorf("failed to read uploaded image")
	}

	if file.Size > maxProductImageSize {
		return "", fmt.Errorf("image must be 5 MB or smaller")
	}

	ext := strings.ToLower(filepath.Ext(file.Filename))
	if !allowedImageExts[ext] {
		return "", fmt.Errorf("unsupported image format (use JPG, PNG, WebP, or GIF)")
	}

	uploadDir := filepath.Join("static", "uploads")
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		return "", fmt.Errorf("could not prepare upload folder")
	}

	filename := fmt.Sprintf("product_%d%s", time.Now().UnixNano(), ext)
	dst := filepath.Join(uploadDir, filename)
	if err := c.SaveUploadedFile(file, dst); err != nil {
		return "", fmt.Errorf("could not save uploaded image")
	}

	return "/static/uploads/" + filename, nil
}

func GetLatestProducts(c *gin.Context) {
	var products []models.Product
	configs.DB.Order("created_at desc").Limit(5).Find(&products)
	c.JSON(http.StatusOK, products)
}

func GetAvailableProducts(c *gin.Context) {
	var products []models.Product
	configs.DB.Where("stock > ?", 0).Find(&products)
	c.JSON(http.StatusOK, products)
}

func CreateProduct(c *gin.Context) {
	c.HTML(http.StatusOK, "createproducts.html", gin.H{
		"activePage": "products",
		"username":   c.GetString("username"),
	})
}

func ListProducts(c *gin.Context) {
	var products []models.Product
	if err := configs.DB.Find(&products).Error; err != nil {
		c.String(http.StatusInternalServerError, "Error fetching products")
		return
	}

	c.HTML(http.StatusOK, "home.html", gin.H{
		"title":      "Latest Available Products",
		"products":   products,
		"activePage": "dashboard",
		"username":   c.GetString("username"),
	})
}

func GetProducts(c *gin.Context) {
	var products []models.Product
	if err := configs.DB.Order("id asc").Find(&products).Error; err != nil {
		c.String(http.StatusInternalServerError, "Error fetching products")
		return
	}

	c.HTML(http.StatusOK, "products.html", gin.H{
		"title":      "Products",
		"products":   products,
		"activePage": "products",
		"username":   c.GetString("username"),
	})
}

func PublicProducts(c *gin.Context) {
	var products []models.Product
	if err := configs.DB.Find(&products).Error; err != nil {
		c.String(http.StatusInternalServerError, "Error fetching products")
		return
	}

	c.HTML(http.StatusOK, "public.html", gin.H{
		"title":    "Latest Available Products",
		"products": products,
	})
}

func EditProductForm(c *gin.Context) {
	id := c.Param("id")
	var product models.Product
	if err := configs.DB.First(&product, id).Error; err != nil {
		c.String(http.StatusNotFound, "Product not found")
		return
	}

	c.HTML(http.StatusOK, "editproduct.html", gin.H{
		"product":    product,
		"activePage": "products",
		"username":   c.GetString("username"),
	})
}

// Create product
func CreateProducts(c *gin.Context) {
	name := strings.TrimSpace(c.PostForm("name"))
	stockStr := strings.TrimSpace(c.PostForm("stock"))
	priceStr := strings.TrimSpace(c.PostForm("price"))

	if name == "" {
		c.HTML(http.StatusBadRequest, "createproducts.html", gin.H{
			"error":      "Product name is required.",
			"activePage": "products",
			"username":   c.GetString("username"),
		})
		return
	}

	stock, err := strconv.Atoi(stockStr)
	if err != nil || stock < 0 {
		c.HTML(http.StatusBadRequest, "createproducts.html", gin.H{
			"error":      "Stock must be a valid non-negative whole number.",
			"activePage": "products",
			"username":   c.GetString("username"),
		})
		return
	}

	price, err := strconv.ParseFloat(priceStr, 64)
	if err != nil || price < 0 {
		c.HTML(http.StatusBadRequest, "createproducts.html", gin.H{
			"error":      "Price must be a valid non-negative number.",
			"activePage": "products",
			"username":   c.GetString("username"),
		})
		return
	}

	imageURL, err := saveUploadedProductImage(c)
	if err != nil {
		c.HTML(http.StatusBadRequest, "createproducts.html", gin.H{
			"error":      err.Error(),
			"activePage": "products",
			"username":   c.GetString("username"),
		})
		return
	}

	product := models.Product{
		Name:     name,
		Stock:    stock,
		Price:    price,
		ImageURL: imageURL,
	}

	if err := configs.DB.Create(&product).Error; err != nil {
		c.HTML(http.StatusInternalServerError, "createproducts.html", gin.H{
			"error":      "Could not save product: " + err.Error(),
			"activePage": "products",
			"username":   c.GetString("username"),
		})
		return
	}

	c.Redirect(http.StatusSeeOther, "/admin/products")
}

func UpdateProduct(c *gin.Context) {
	id := c.Param("id")

	var product models.Product
	if err := configs.DB.First(&product, id).Error; err != nil {
		c.String(http.StatusNotFound, "Product not found")
		return
	}

	name := strings.TrimSpace(c.PostForm("name"))
	stockStr := strings.TrimSpace(c.PostForm("stock"))
	priceStr := strings.TrimSpace(c.PostForm("price"))

	stock, err := strconv.Atoi(stockStr)
	if err != nil || stock < 0 {
		c.HTML(http.StatusBadRequest, "editproduct.html", gin.H{
			"product":    product,
			"error":      "Stock must be a valid non-negative whole number.",
			"activePage": "products",
			"username":   c.GetString("username"),
		})
		return
	}

	price, err := strconv.ParseFloat(priceStr, 64)
	if err != nil || price < 0 {
		c.HTML(http.StatusBadRequest, "editproduct.html", gin.H{
			"product":    product,
			"error":      "Price must be a valid non-negative number.",
			"activePage": "products",
			"username":   c.GetString("username"),
		})
		return
	}

	if name == "" {
		c.HTML(http.StatusBadRequest, "editproduct.html", gin.H{
			"product":    product,
			"error":      "Product name is required.",
			"activePage": "products",
			"username":   c.GetString("username"),
		})
		return
	}

	uploadedURL, err := saveUploadedProductImage(c)
	if err != nil {
		c.HTML(http.StatusBadRequest, "editproduct.html", gin.H{
			"product":    product,
			"error":      err.Error(),
			"activePage": "products",
			"username":   c.GetString("username"),
		})
		return
	}

	product.Name = name
	product.Stock = stock
	product.Price = price

	if uploadedURL != "" {
		product.ImageURL = uploadedURL
	} else if c.PostForm("remove_image") == "true" {
		product.ImageURL = ""
	}

	configs.DB.Save(&product)
	c.Redirect(http.StatusFound, "/admin/products")
}

func DeleteProduct(c *gin.Context) {
	id := c.Param("id")

	// ❌ SEBELUMNYA (BUG): Menghapus User bukan Product karena salah passing struct &models.User{}
	// if err := configs.DB.Delete(&models.User{}, id).Error; err != nil {
	// 	c.String(http.StatusInternalServerError, "Failed to delete user")
	// 	return
	// }

	// ✅ PERBAIKAN: Menggunakan &models.Product{} agar yang terhapus adalah data produk
	if err := configs.DB.Delete(&models.Product{}, id).Error; err != nil {
		c.String(http.StatusInternalServerError, "Failed to delete product")
		return
	}

	// After delete, go back to products list
	c.Redirect(http.StatusFound, "/admin/products")
}

// Update product
// func UpdateProduct(c *gin.Context) {
// 	id := c.Param("id")
// 	var product models.Product
// 	if err := configs.DB.First(&product, id).Error; err != nil {
// 		c.JSON(http.StatusNotFound, gin.H{"error": "Product not found"})
// 		return
// 	}

// 	if err := c.ShouldBindJSON(&product); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
// 		return
// 	}
// 	configs.DB.Save(&product)
// 	c.JSON(http.StatusOK, product)
// }

// Delete product
// func DeleteProduct(c *gin.Context) {
// 	id := c.Param("id")
// 	if err := configs.DB.Delete(&models.Product{}, id).Error; err != nil {
// 		c.JSON(http.StatusNotFound, gin.H{"error": "Product not found"})
// 		return
// 	}
// 	c.JSON(http.StatusOK, gin.H{"message": "Product deleted"})
// }

// func ExportProducts(c *gin.Context) {
// 	var products []models.Product
// 	configs.DB.Find(&products)

// 	f := excelize.NewFile()
// 	sheet := "Products"
// 	index, _ := f.NewSheet(sheet)

// 	// Header
// 	headers := []string{"ID", "Name", "Stock", "CreatedAt"}
// 	for i, h := range headers {
// 		cell := fmt.Sprintf("%c1", 'A'+i)
// 		f.SetCellValue(sheet, cell, h)
// 	}

// 	// Rows
// 	for i, p := range products {
// 		row := i + 2
// 		f.SetCellValue(sheet, fmt.Sprintf("A%d", row), p.ID)
// 		f.SetCellValue(sheet, fmt.Sprintf("B%d", row), p.Name)
// 		f.SetCellValue(sheet, fmt.Sprintf("C%d", row), p.Stock)
// 		f.SetCellValue(sheet, fmt.Sprintf("D%d", row), p.CreatedAt.Format(time.RFC3339))
// 	}

// 	f.SetActiveSheet(index)

// 	// Write file to response
// 	filename := "products.xlsx"
// 	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
// 	c.Header("Content-Disposition", "attachment; filename="+filename)
// 	c.Header("File-Name", filename)
// 	c.Header("Content-Transfer-Encoding", "binary")
// 	_ = f.Write(c.Writer)
// }

func UpdateUserAPI(c *gin.Context) {
	id := c.Param("id")

	// Find user
	var user models.User
	if err := configs.DB.First(&user, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	// Bind JSON body
	var input struct {
		Username string `json:"username"`
		Email    string `json:"email"`
		IsActive bool   `json:"is_active"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Update fields
	user.Username = input.Username
	user.Email = input.Email
	user.IsActive = input.IsActive

	configs.DB.Save(&user)

	c.JSON(http.StatusOK, gin.H{
		"message": "User updated successfully",
		"user":    user,
	})
}

func GetProductsAPI(c *gin.Context) {
	var products []models.Product
	if err := configs.DB.Find(&products).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error fetching products"})
		return
	}

	c.JSON(http.StatusOK, products)
}
