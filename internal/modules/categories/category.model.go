package categories

import (
	"github.com/alive1258/restaurant-management-api/internal/models"
	"github.com/google/uuid"
)

type Category struct {
	models.BaseModel
	BranchID    uuid.UUID `gorm:"type:uuid;not null;index" json:"branch_id"`
	Name        string    `gorm:"size:100;not null" json:"name"`
	Description string    `gorm:"type:text" json:"description"`
	Image       string    `gorm:"size:255" json:"image"`
	SortOrder   int       `gorm:"default:0" json:"sort_order"`
	IsActive    bool      `gorm:"default:true" json:"is_active"`
}