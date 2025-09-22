package controllers

import (
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// ==================== Model ====================
type Product struct {
	ID          uint      `gorm:"primaryKey;column:id" json:"id"`
	Nama        string    `gorm:"column:nama" json:"nama"`
	Merek       string    `gorm:"column:merek" json:"merek"`
	Kategori    string    `gorm:"column:kategori" json:"kategori"`
	Harga       int       `gorm:"column:harga" json:"harga"`
	TanggalBeli string    `gorm:"column:tanggal_beli" json:"tanggalBeli"`
	Rating      int       `gorm:"column:rating" json:"rating"`
	Catatan     string    `gorm:"column:catatan" json:"catatan"`
	Status      string    `gorm:"column:status" json:"status"`
	FotoURL     string    `gorm:"column:foto_url" json:"foto"`
	CreatedAt   time.Time `gorm:"column:created_at" json:"createdAt"`
}

// ==================== Global DB ====================
var DB *gorm.DB

func SetDB(db *gorm.DB) {
	DB = db
}

// ==================== Upload Helper ====================
func saveFile(file *multipart.FileHeader) (string, error) {
	ext := filepath.Ext(file.Filename)
	filename := "product_" + strconv.FormatInt(time.Now().Unix(), 10) + ext
	path := "uploads/" + filename

	src, err := file.Open()
	if err != nil {
		return "", err
	}
	defer src.Close()

	dst, err := os.Create(path)
	if err != nil {
		return "", err
	}
	defer dst.Close()

	_, err = io.Copy(dst, src)
	return filename, err
}

// ==================== CRUD Handlers ====================
func GetProducts(c *gin.Context) {
	var products []Product
	if err := DB.Order("created_at desc").Find(&products).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	for i := range products {
		if products[i].FotoURL != "" {
			products[i].FotoURL = "http://localhost:8080/uploads/" + products[i].FotoURL
		}
	}

	c.JSON(http.StatusOK, products)
}

func CreateProduct(c *gin.Context) {
	var product Product
	product.Nama = c.PostForm("nama")
	product.Merek = c.PostForm("merek")
	product.Kategori = c.PostForm("kategori")
	product.Harga, _ = strconv.Atoi(c.PostForm("harga"))
	product.TanggalBeli = c.PostForm("tanggalBeli")
	product.Rating, _ = strconv.Atoi(c.PostForm("rating"))
	product.Catatan = c.PostForm("catatan")
	product.Status = c.PostForm("status")

	file, err := c.FormFile("foto")
	if err == nil {
		filename, err := saveFile(file)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal upload foto"})
			return
		}
		product.FotoURL = filename
	}

	if err := DB.Create(&product).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 🔥 format sama dengan GetProducts
	if product.FotoURL != "" {
		product.FotoURL = "http://localhost:8080/uploads/" + product.FotoURL
	}

	c.JSON(http.StatusCreated, product)
}

func UpdateProduct(c *gin.Context) {
	id := c.Param("id")
	var product Product

	if err := DB.First(&product, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Produk tidak ditemukan"})
		return
	}

	product.Nama = c.PostForm("nama")
	product.Merek = c.PostForm("merek")
	product.Kategori = c.PostForm("kategori")
	product.Harga, _ = strconv.Atoi(c.PostForm("harga"))
	product.TanggalBeli = c.PostForm("tanggalBeli")
	product.Rating, _ = strconv.Atoi(c.PostForm("rating"))
	product.Catatan = c.PostForm("catatan")
	product.Status = c.PostForm("status")

	file, err := c.FormFile("foto")
	if err == nil {
		filename, err := saveFile(file)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal upload foto"})
			return
		}
		product.FotoURL = filename
	}

	if err := DB.Save(&product).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 🔥 format sama dengan GetProducts
	if product.FotoURL != "" {
		product.FotoURL = "http://localhost:8080/uploads/" + product.FotoURL
	}

	c.JSON(http.StatusOK, product)
}

func DeleteProduct(c *gin.Context) {
	id := c.Param("id")
	if err := DB.Delete(&Product{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Produk berhasil dihapus!"})
}
