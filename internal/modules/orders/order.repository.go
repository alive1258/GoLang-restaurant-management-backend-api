package orders

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Repository struct{ db *gorm.DB }
func NewRepository(db *gorm.DB) *Repository { return &Repository{db: db} }
func (r *Repository) DB() *gorm.DB { return r.db }

func (r *Repository) FindAll(bid uuid.UUID, status string, limit, offset int) ([]Order, int64, error) {
	q := r.db.Model(&Order{}).Where("branch_id = ?", bid)
	if status != "" { q = q.Where("status = ?", status) }
	var total int64
	q.Count(&total)
	var list []Order
	err := q.Preload("Items").Order("created_at DESC").Limit(limit).Offset(offset).Find(&list).Error
	return list, total, err
}
func (r *Repository) FindByID(id uuid.UUID) (*Order, error) {
	var o Order
	if err := r.db.Preload("Items").First(&o, "id = ?", id).Error; err != nil { return nil, err }
	return &o, nil
}
func (r *Repository) UpdateStatus(orderID uuid.UUID, from, to string, by uuid.UUID) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&Order{}).Where("id = ?", orderID).Update("status", to).Error; err != nil {
			return err
		}
		h := &OrderStatusHistory{
			OrderID: orderID, FromStatus: from, ToStatus: to, ChangedBy: &by,
		}
		return tx.Create(h).Error
	})
}