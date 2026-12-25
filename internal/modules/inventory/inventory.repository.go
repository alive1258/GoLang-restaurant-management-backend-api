package inventory

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Repository struct{ db *gorm.DB }
func NewRepository(db *gorm.DB) *Repository { return &Repository{db: db} }
func (r *Repository) DB() *gorm.DB { return r.db }

func (r *Repository) CreateItem(i *InventoryItem) error { return r.db.Create(i).Error }
func (r *Repository) FindAll(bid uuid.UUID) ([]InventoryItem, error) {
	var list []InventoryItem
	err := r.db.Where("branch_id = ?", bid).Find(&list).Error
	return list, err
}
func (r *Repository) FindByID(id uuid.UUID) (*InventoryItem, error) {
	var i InventoryItem
	if err := r.db.First(&i, "id = ?", id).Error; err != nil { return nil, err }
	return &i, nil
}
func (r *Repository) LowStock(bid uuid.UUID) ([]InventoryItem, error) {
	var list []InventoryItem
	err := r.db.Where("branch_id = ? AND quantity <= low_stock_threshold", bid).Find(&list).Error
	return list, err
}
func (r *Repository) AdjustStock(itemID uuid.UUID, qty float64, mtype string, note string) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		var item InventoryItem
		if err := tx.Set("gorm:query_option", "FOR UPDATE").First(&item, "id = ?", itemID).Error; err != nil {
			return err
		}
		item.Quantity += qty
		if err := tx.Save(&item).Error; err != nil { return err }
		mv := &StockMovement{
			InventoryItemID: itemID, MovementType: mtype, Quantity: qty, Note: note,
		}
		return tx.Create(mv).Error
	})
}
func (r *Repository) Movements(itemID uuid.UUID) ([]StockMovement, error) {
	var list []StockMovement
	err := r.db.Where("inventory_item_id = ?", itemID).Order("created_at DESC").Find(&list).Error
	return list, err
}