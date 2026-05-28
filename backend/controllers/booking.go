package controllers

import (
	"net/http"
	"strconv"

	"pet-hotwater-system/config"
	"pet-hotwater-system/models"
	"pet-hotwater-system/services"

	"github.com/gin-gonic/gin"
)

type BookingController struct {
	boilerService *services.BoilerService
}

func NewBookingController() *BookingController {
	return &BookingController{
		boilerService: services.NewBoilerService(),
	}
}

func (c *BookingController) CreateBooking(ctx *gin.Context) {
	var req struct {
		BathroomID uint    `json:"bathroom_id" binding:"required"`
		PetName    string  `json:"pet_name" binding:"required"`
		PetType    string  `json:"pet_type" binding:"required"`
		TargetTemp float64 `json:"target_temp"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.TargetTemp == 0 {
		req.TargetTemp = 38.0
	}

	adjustedTemp, tempMode := models.AdjustTempForLargeDog(req.TargetTemp, req.PetType)

	tx := config.DB.Begin()
	if tx.Error != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "failed to begin transaction"})
		return
	}
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	var bathroom models.Bathroom
	if err := tx.First(&bathroom, req.BathroomID).Error; err != nil {
		tx.Rollback()
		ctx.JSON(http.StatusNotFound, gin.H{"error": "bathroom not found"})
		return
	}

	if bathroom.Status != "idle" {
		tx.Rollback()
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "bathroom is not available"})
		return
	}

	booking := models.Booking{
		BathroomID: req.BathroomID,
		PetName:    req.PetName,
		PetType:    req.PetType,
		TargetTemp: adjustedTemp,
		Status:     "pending",
		TempMode:   tempMode,
	}

	if err := tx.Create(&booking).Error; err != nil {
		tx.Rollback()
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	bathroom.Status = "occupied"
	if err := tx.Save(&bathroom).Error; err != nil {
		tx.Rollback()
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if err := tx.Commit().Error; err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "failed to commit transaction"})
		return
	}

	if err := c.boilerService.StartBoiler(booking.ID, adjustedTemp); err != nil {
		c.rollbackBookingStatus(booking.ID)
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	booking.TempMode = tempMode
	ctx.JSON(http.StatusCreated, booking)
}

func (c *BookingController) rollbackBookingStatus(bookingID uint) {
	tx := config.DB.Begin()
	if tx.Error != nil {
		return
	}
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	var booking models.Booking
	if err := tx.First(&booking, bookingID).Error; err != nil {
		tx.Rollback()
		return
	}

	booking.Status = "failed"
	booking.BoilerStatus = "off"
	if err := tx.Save(&booking).Error; err != nil {
		tx.Rollback()
		return
	}

	var bathroom models.Bathroom
	if err := tx.First(&bathroom, booking.BathroomID).Error; err != nil {
		tx.Rollback()
		return
	}

	bathroom.Status = "idle"
	if err := tx.Save(&bathroom).Error; err != nil {
		tx.Rollback()
		return
	}

	tx.Commit()
}

func (c *BookingController) GetBooking(ctx *gin.Context) {
	id, _ := strconv.Atoi(ctx.Param("id"))

	var booking models.Booking
	if err := config.DB.First(&booking, id).Error; err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "booking not found"})
		return
	}

	_, tempMode := models.AdjustTempForLargeDog(booking.TargetTemp, booking.PetType)
	booking.TempMode = tempMode

	ctx.JSON(http.StatusOK, booking)
}

func (c *BookingController) ListBookings(ctx *gin.Context) {
	var bookings []models.Booking
	config.DB.Order("created_at desc").Find(&bookings)

	for i := range bookings {
		_, tempMode := models.AdjustTempForLargeDog(bookings[i].TargetTemp, bookings[i].PetType)
		bookings[i].TempMode = tempMode
	}

	ctx.JSON(http.StatusOK, bookings)
}

func (c *BookingController) CompleteBooking(ctx *gin.Context) {
	id, _ := strconv.Atoi(ctx.Param("id"))

	if err := c.boilerService.StopBoiler(uint(id)); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	tx := config.DB.Begin()
	if tx.Error != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "failed to begin transaction"})
		return
	}
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	var booking models.Booking
	if err := tx.First(&booking, id).Error; err != nil {
		tx.Rollback()
		ctx.JSON(http.StatusNotFound, gin.H{"error": "booking not found"})
		return
	}

	booking.Status = "completed"
	booking.BoilerStatus = "off"
	if err := tx.Save(&booking).Error; err != nil {
		tx.Rollback()
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var bathroom models.Bathroom
	if err := tx.First(&bathroom, booking.BathroomID).Error; err != nil {
		tx.Rollback()
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	bathroom.Status = "idle"
	if err := tx.Save(&bathroom).Error; err != nil {
		tx.Rollback()
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if err := tx.Commit().Error; err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "failed to commit transaction"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "booking completed"})
}

func (c *BookingController) GetTempLogs(ctx *gin.Context) {
	bookingID, _ := strconv.Atoi(ctx.Param("id"))

	var logs []models.TempLog
	config.DB.Where("booking_id = ?", bookingID).Order("timestamp asc").Find(&logs)

	ctx.JSON(http.StatusOK, logs)
}
