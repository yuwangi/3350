package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"backend/models"
	"backend/service"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var db *gorm.DB

func initDB() {
	dsn := "root:root@tcp(db:3306)/excel_db?charset=utf8mb4&parseTime=True&loc=Local"
	var err error
	// Wait for DB to be ready
	for i := 0; i < 10; i++ {
		db, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
		if err == nil {
			break
		}
		log.Printf("等待数据库连接... %v", err)
		time.Sleep(2 * time.Second)
	}
	if err != nil {
		log.Fatal("无法连接数据库:", err)
	}

	db.AutoMigrate(&models.ExcelRecord{})
}

func main() {
	initDB()

	r := gin.Default()
	r.Use(cors.Default())

	// 静态文件服务
	r.Static("/outputs", "./outputs")

	api := r.Group("/api")
	{
		api.POST("/upload", handleUpload)
		api.GET("/records", handleGetRecords)
		api.DELETE("/records/:id", handleDeleteRecord)
		api.GET("/generate-test", handleGenerateTest)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8350"
	}
	r.Run(":" + port)
}

func handleUpload(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的文件"})
		return
	}

	// 保存文件
	filename := fmt.Sprintf("%d_%s", time.Now().Unix(), file.Filename)
	uploadPath := filepath.Join("uploads", filename)
	if err := c.SaveUploadedFile(file, uploadPath); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "保存文件失败"})
		return
	}

	record := models.ExcelRecord{
		OriginalName: file.Filename,
		FileName:     filename,
		Status:       "processing",
	}
	db.Create(&record)

	// 处理文件
	dstPath, err := service.ProcessExcel(uploadPath)
	if err != nil {
		record.Status = "failed"
		db.Save(&record)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "处理文件失败: " + err.Error()})
		return
	}

	// 移动处理后的文件到 outputs
	ext := filepath.Ext(file.Filename)
	base := file.Filename[:len(file.Filename)-len(ext)]
	finalName := base + "_ok" + ext
	finalPath := filepath.Join("outputs", finalName)
	if err := os.Rename(dstPath, finalPath); err != nil {
		// 如果 Rename 失败（跨分区），尝试 Copy
		content, _ := os.ReadFile(dstPath)
		os.WriteFile(finalPath, content, 0644)
	}

	record.Status = "completed"
	record.FileName = finalName
	db.Save(&record)

	c.JSON(http.StatusOK, record)
}

func handleGetRecords(c *gin.Context) {
	var records []models.ExcelRecord
	db.Order("created_at desc").Find(&records)
	c.JSON(http.StatusOK, records)
}

func handleDeleteRecord(c *gin.Context) {
	id := c.Param("id")
	var record models.ExcelRecord
	if err := db.First(&record, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "记录不存在"})
		return
	}

	// 删除物理文件
	filePath := filepath.Join("outputs", record.FileName)
	os.Remove(filePath)
	uploadPath := filepath.Join("uploads", record.FileName)
	os.Remove(uploadPath)

	db.Delete(&record)
	c.JSON(http.StatusOK, gin.H{"message": "删除成功"})
}

func handleGenerateTest(c *gin.Context) {
	filename := "test.xlsx"
	filePath := filepath.Join("outputs", filename)
	if err := service.GenerateTestData(filePath); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "生成测试文件失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"url": "/outputs/" + filename})
}
