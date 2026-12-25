package restaurants

import (
	"github.com/google/uuid"

	"github.com/alive1258/restaurant-management-api/internal/models"
)

type Restaurant struct {
	models.BaseModel

	Name        string `gorm:"size:150;not null" json:"name"`
	Slug        string `gorm:"size:180;uniqueIndex;not null" json:"slug"`
	Description string `gorm:"type:text" json:"description"`
	Email       string `gorm:"size:150" json:"email"`
	Phone       string `gorm:"size:30" json:"phone"`
	Address     string `gorm:"type:text" json:"address"`
	Logo        string `gorm:"size:255" json:"logo"`
	IsActive    bool   `gorm:"default:true" json:"is_active"`
}

type Branch struct {
	models.BaseModel

	RestaurantID uuid.UUID `gorm:"type:uuid;not null;index" json:"restaurant_id"`
	Name         string    `gorm:"size:150;not null" json:"name"`
	Code         string    `gorm:"size:50;not null" json:"code"`
	Address      string    `gorm:"type:text" json:"address"`
	Phone        string    `gorm:"size:30" json:"phone"`
	IsActive     bool      `gorm:"default:true" json:"is_active"`
}