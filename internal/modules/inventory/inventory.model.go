package inventory

import (
	"github.com/alive1258/restaurant-management-api/internal/models"
	"github.com/google/uuid"
)

type InventoryItem struct {
	models.BaseModel
	BranchID           uuid.UUID `gorm:"type:uuid;not null;index" json:"branch_id"`
	IngredientID       uuid.UUID `gorm:"type:uuid;not null" json:"ingredient_id"`
	Quantity           float64   `gorm:"type:numeric(14,3);not null;default:0" json:"quantity"`
	LowStockThreshold  float64   `gorm:"type:numeric(14,3);default:0" json:"low_stock_threshold"`
	UnitCost           int64     `gorm:"default:0" json:"unit_cost"`
}

type StockMovement struct {
	models.BaseModel
	InventoryItemID uuid.UUID  `gorm:"type:uuid;not null;index" json:"inventory_item_id"`
	MovementType    string     `gorm:"size:40;not null" json:"movement_type"`
	Quantity        float64    `gorm:"type:numeric(14,3);not null" json:"quantity"`
	ReferenceID     *uuid.UUID `gorm:"type:uuid" json:"reference_id"`
	Note            string     `gorm:"type:text" json:"note"`
}