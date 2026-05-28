package services

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"os"
	"sync"
	"time"

	"pet-hotwater-system/config"
	"pet-hotwater-system/models"
)

type BoilerService struct {
	monitoring map[uint]bool
	mu         sync.Mutex
}

var boilerService *BoilerService

func NewBoilerService() *BoilerService {
	if boilerService == nil {
		boilerService = &BoilerService{
			monitoring: make(map[uint]bool),
		}
	}
	return boilerService
}

type BoilerCommand struct {
	BookingID  uint    `json:"booking_id"`
	TargetTemp float64 `json:"target_temp"`
}

func (s *BoilerService) StartBoiler(bookingID uint, targetTemp float64) error {
	apiURL := os.Getenv("BOILER_API_URL") + "/start"

	cmd := BoilerCommand{
		BookingID:  bookingID,
		TargetTemp: targetTemp,
	}

	jsonData, _ := json.Marshal(cmd)
	resp, err := http.Post(apiURL, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("failed to call boiler API: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("boiler API returned status: %d", resp.StatusCode)
	}

	tx := config.DB.Begin()
	if tx.Error != nil {
		return fmt.Errorf("failed to begin transaction: %v", tx.Error)
	}
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	var booking models.Booking
	if err := tx.First(&booking, bookingID).Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("booking not found: %v", err)
	}

	booking.BoilerStatus = "running"
	booking.Status = "heating"
	now := time.Now()
	booking.StartTime = &now

	if err := tx.Save(&booking).Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("failed to update booking: %v", err)
	}

	if err := tx.Commit().Error; err != nil {
		return fmt.Errorf("failed to commit transaction: %v", err)
	}

	s.StartMonitoring(bookingID, targetTemp)

	return nil
}

func (s *BoilerService) StartMonitoring(bookingID uint, targetTemp float64) {
	s.mu.Lock()
	if s.monitoring[bookingID] {
		s.mu.Unlock()
		return
	}
	s.monitoring[bookingID] = true
	s.mu.Unlock()

	go func() {
		currentTemp := 20.0

		for {
			s.mu.Lock()
			if !s.monitoring[bookingID] {
				s.mu.Unlock()
				break
			}
			s.mu.Unlock()

			tx := config.DB.Begin()
			if tx.Error != nil {
				time.Sleep(2 * time.Second)
				continue
			}

			var booking models.Booking
			if err := tx.First(&booking, bookingID).Error; err != nil {
				tx.Rollback()
				break
			}

			if booking.Status == "completed" || booking.Status == "cancelled" {
				tx.Rollback()
				s.StopMonitoring(bookingID)
				break
			}

			if currentTemp < targetTemp {
				currentTemp += 0.5 + rand.Float64()*0.3
			} else {
				currentTemp += (rand.Float64() - 0.5) * 0.4
			}

			if currentTemp > targetTemp+2 {
				currentTemp = targetTemp + 1
			}

			booking.CurrentTemp = currentTemp

			if currentTemp >= targetTemp-0.5 && currentTemp <= targetTemp+0.5 {
				booking.Status = "ready"
			}

			if err := tx.Save(&booking).Error; err != nil {
				tx.Rollback()
				time.Sleep(2 * time.Second)
				continue
			}

			tempLog := models.TempLog{
				BookingID: bookingID,
				Temp:      currentTemp,
				Timestamp: time.Now(),
			}
			if err := tx.Create(&tempLog).Error; err != nil {
				tx.Rollback()
				time.Sleep(2 * time.Second)
				continue
			}

			if err := tx.Commit().Error; err != nil {
				time.Sleep(2 * time.Second)
				continue
			}

			time.Sleep(2 * time.Second)
		}
	}()
}

func (s *BoilerService) StopMonitoring(bookingID uint) {
	s.mu.Lock()
	delete(s.monitoring, bookingID)
	s.mu.Unlock()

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

	booking.BoilerStatus = "off"
	if booking.Status != "completed" && booking.Status != "cancelled" {
		booking.Status = "completed"
	}
	now := time.Now()
	booking.EndTime = &now

	if err := tx.Save(&booking).Error; err != nil {
		tx.Rollback()
		return
	}

	tx.Commit()
}

func (s *BoilerService) StopBoiler(bookingID uint) error {
	apiURL := os.Getenv("BOILER_API_URL") + "/stop"

	cmd := map[string]uint{"booking_id": bookingID}
	jsonData, _ := json.Marshal(cmd)
	resp, err := http.Post(apiURL, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("failed to call boiler API: %v", err)
	}
	defer resp.Body.Close()

	s.StopMonitoring(bookingID)
	return nil
}
