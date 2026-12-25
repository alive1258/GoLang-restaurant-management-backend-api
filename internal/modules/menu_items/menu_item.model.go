package menu_items

import (
	"github.com/alive1258/restaurant-management-api/internal/models"
	"github.com/google/uuid"
	"gorm.io/datatypes"
)

type MenuItem struct {
	models.BaseModel
	BranchID        uuid.UUID      `gorm:"type:uuid;not null;index" json:"branch_id"`
	CategoryID      uuid.UUID      `gorm:"type:uuid;not null;index" json:"category_id"`
	Name            string         `gorm:"size:150;not null" json:"name"`
	Description     string         `gorm:"type:text" json:"description"`
	SKU             string         `gorm:"size:80;index" json:"sku"`
	Price           int64          `gorm:"not null" json:"price"`
	Image           string         `gorm:"size:255" json:"image"`
	PreparationTime int            `gorm:"default:0" json:"preparation_time"`
	Attributes      datatypes.JSON `gorm:"type:jsonb" json:"attributes"`
	IsAvailable     bool           `gorm:"default:true" json:"is_available"`
}