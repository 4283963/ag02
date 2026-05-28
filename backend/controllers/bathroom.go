package controllers

import (
	"net/http"

	"pet-hotwater-system/config"
	"pet-hotwater-system/models"

	"github.com/gin-gonic/gin"
)

type BathroomController struct{}

func NewBathroomController() *BathroomController {
	return &BathroomController{}
}

func (c *BathroomController) List(ctx *gin.Context) {
	var bathrooms []models.Bathroom
	config.DB.Find(&bathrooms)
	ctx.JSON(http.StatusOK, bathrooms)
}

func (c *BathroomController) Create(ctx *gin.Context) {
	var req struct {
		Name string `json:"name" binding:"required"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	bathroom := models.Bathroom{
		Name:   req.Name,
		Status: "idle",
	}

	if err := config.DB.Create(&bathroom).Error; err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, bathroom)
}
