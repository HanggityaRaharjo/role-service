package main

import (
	"log"
	"net/http"
	"os"
	"role-service/internal/config"
	"role-service/internal/handler"
	"role-service/internal/model"
	"role-service/internal/repository"
	"role-service/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("File .env tidak ditemukan, menggunakan environment sistem")
	}

	db := config.ConnectDatabase()

	if err := db.AutoMigrate(&model.Role{}); err != nil {
		log.Fatalf("Gagal melakukan AutoMigrate: %v", err)
	}

	roleRepo := repository.NewRoleRepository(db)
	roleSvc := service.NewRoleService(roleRepo)
	roleHandler := handler.NewRoleHandler(roleSvc)

	if err := roleSvc.SeedDefaultRoles(); err != nil {
		log.Printf("Peringatan saat seeding default roles: %v", err)
	}

	r := gin.Default()

	// Middleware CORS untuk komunikasi dengan Frontend
	r.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, PATCH, DELETE")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})

	r.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "success",
			"message": "Role Service aktif & Database terhubung!",
		})
	})

	v1 := r.Group("/api/v1")
	{
		roles := v1.Group("/roles")
		{
			roles.GET("", roleHandler.GetRoles)
			roles.GET("/code/:code", roleHandler.GetRoleByCode) // <-- Taruh di ATAS /:id
			roles.GET("/:id", roleHandler.GetRoleByID)
			roles.POST("", roleHandler.CreateRole)
			roles.PUT("/:id", roleHandler.UpdateRole)
			roles.DELETE("/:id", roleHandler.DeleteRole)
		}
	}

	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8081"
	}

	log.Printf("Role Service berjalan di port %s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("Gagal menjalankan server: %v", err)
	}
}