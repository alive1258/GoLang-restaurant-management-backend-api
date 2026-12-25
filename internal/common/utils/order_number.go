package utils

import (
	"fmt"
	"time"

	"gorm.io/gorm"

	"github.com/alive1258/restaurant-management-api/internal/models"
)

func GenerateOrderNumber(db *gorm.DB, branchID string) string {
	date := time.Now().Format("20060102")
	var count int64
	db.Model(&models.Order{}).Where("DATE(created_at) = CURRENT_DATE").Count(&count)
	return fmt.Sprintf("ORD-%s-%04d", date, count+1)
}