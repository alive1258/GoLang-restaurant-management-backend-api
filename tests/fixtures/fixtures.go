package fixtures

import (
	"github.com/alive1258/restaurant-management-api/internal/modules/menu_items"
	"github.com/google/uuid"
)

func SampleMenuItem(branchID, categoryID uuid.UUID) *menu_items.MenuItem {
	return &menu_items.MenuItem{
		BranchID:    branchID,
		CategoryID:  categoryID,
		Name:        "Chicken Burger",
		Price:       35000, // 350.00 BDT
		IsAvailable: true,
	}
}