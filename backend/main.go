package main

import (
	"log"
	"os"

	"pet-hotwater-system/config"
	"pet-hotwater-system/controllers"
	"pet-hotwater-system/models"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("Warning: No .env file found")
	}

	config.InitDB()

	config.DB.AutoMigrate(&models.Bathroom{}, &models.Booking{}, &models.TempLog{})

	initSeedData()

	r := gin.Default()

	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"*"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	api := r.Group("/api/v1")
	{
		bathroomCtrl := controllers.NewBathroomController()
		api.GET("/bathrooms", bathroomCtrl.List)
		api.POST("/bathrooms", bathroomCtrl.Create)

		bookingCtrl := controllers.NewBookingController()
		api.POST("/bookings", bookingCtrl.CreateBooking)
		api.GET("/bookings", bookingCtrl.ListBookings)
		api.GET("/bookings/:id", bookingCtrl.GetBooking)
		api.POST("/bookings/:id/complete", bookingCtrl.CompleteBooking)
		api.GET("/bookings/:id/templogs", bookingCtrl.GetTempLogs)

		boilerCtrl := controllers.NewBoilerController()
		api.POST("/boiler/start", boilerCtrl.Start)
		api.POST("/boiler/stop", boilerCtrl.Stop)
	}

	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("Server running on port %s", port)
	r.Run(":" + port)
}

func initSeedData() {
	var count int64
	config.DB.Model(&models.Bathroom{}).Count(&count)
	if count == 0 {
		bathrooms := []models.Bathroom{
			{Name: "洗澡房 A", Status: "idle"},
			{Name: "洗澡房 B", Status: "idle"},
			{Name: "洗澡房 C", Status: "idle"},
		}
		config.DB.Create(&bathrooms)
		log.Println("Seed data created: 3 bathrooms")
	}
}
