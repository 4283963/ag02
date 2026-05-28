package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type BoilerController struct{}

func NewBoilerController() *BoilerController {
	return &BoilerController{}
}

func (c *BoilerController) Start(ctx *gin.Context) {
	var req struct {
		BookingID  uint    `json:"booking_id"`
		TargetTemp float64 `json:"target_temp"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message":     "boiler started",
		"booking_id":  req.BookingID,
		"target_temp": req.TargetTemp,
		"status":      "running",
	})
}

func (c *BoilerController) Stop(ctx *gin.Context) {
	var req struct {
		BookingID uint `json:"booking_id"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message":    "boiler stopped",
		"booking_id": req.BookingID,
		"status":     "off",
	})
}
