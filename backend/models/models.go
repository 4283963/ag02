package models

import (
	"strings"
	"time"

	"gorm.io/gorm"
)

var LargeLongHairDogs = map[string]bool{
	"alaskan_malamute": true,
	"samoyed":          true,
	"golden_retriever": true,
	"labrador":         true,
	"husky":            true,
	"german_shepherd":  true,
	"border_collie":    true,
}

func IsLargeLongHairDog(petType string) bool {
	return LargeLongHairDogs[strings.ToLower(petType)]
}

func AdjustTempForLargeDog(targetTemp float64, petType string) (float64, string) {
	if IsLargeLongHairDog(petType) {
		return targetTemp - 2.0, "长毛犬耐凉模式"
	}
	return targetTemp, ""
}

type Bathroom struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	Name      string         `gorm:"size:50;not null" json:"name"`
	Status    string         `gorm:"size:20;default:'idle'" json:"status"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

type Booking struct {
	ID           uint           `gorm:"primaryKey" json:"id"`
	BathroomID   uint           `gorm:"not null;index" json:"bathroom_id"`
	PetName      string         `gorm:"size:50" json:"pet_name"`
	PetType      string         `gorm:"size:30" json:"pet_type"`
	TargetTemp   float64        `gorm:"default:38.0" json:"target_temp"`
	Status       string         `gorm:"size:20;default:'pending'" json:"status"`
	BoilerStatus string         `gorm:"size:20;default:'off'" json:"boiler_status"`
	CurrentTemp  float64        `gorm:"default:0" json:"current_temp"`
	TempMode     string         `gorm:"-" json:"temp_mode,omitempty"`
	StartTime    *time.Time     `json:"start_time"`
	EndTime      *time.Time     `json:"end_time"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}

type TempLog struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	BookingID uint      `gorm:"not null;index" json:"booking_id"`
	Temp      float64   `gorm:"not null" json:"temp"`
	Timestamp time.Time `gorm:"index" json:"timestamp"`
}
