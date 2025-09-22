package main

import (
	"beautylog-backend/controllers"
	"fmt"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func main() {
	// ==================== DB Setup ====================
	dsn := "root:@tcp(127.0.0.1:3306)/beautylog_db?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		panic("Failed to connect database: " + err.Error())
	}

	// Auto migrate
	// db.AutoMigrate(&controllers.Product{})

	// Kirim DB ke controller
	controllers.SetDB(db)

	// ==================== Router ====================
	r := gin.Default()

	r.Use(cors.New(cors.Config{
		AllowAllOrigins: true, // boleh diakses dari port/domain mana saja
		AllowMethods:    []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:    []string{"Origin", "Content-Type", "Accept", "Authorization"},
	}))

	// Setup folder upload
	r.Static("/uploads", "./uploads")

	// Routes
	r.GET("/products", controllers.GetProducts)
	r.POST("/products", controllers.CreateProduct)
	r.PUT("/products/:id", controllers.UpdateProduct)
	r.DELETE("/products/:id", controllers.DeleteProduct)

	fmt.Println("🚀 Server running at http://localhost:8080")
	r.Run(":8080")
}
