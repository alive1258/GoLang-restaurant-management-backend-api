package tables

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Repository struct{ db *gorm.DB }
func NewRepository(db *gorm.DB) *Repository { return &Repository{db: db} }

func (r *Repository) Create(t *DiningTable) error { return r.db.Create(t).Error }
func (r *Repository) FindAll(bid uuid.UUID) ([]DiningTable, error) {
	var list []DiningTable
	err := r.db.Where("branch_id = ?", bid).Order("table_number").Find(&list).Error
	return list, err
}
func (r *Repository) FindByID(id uuid.UUID) (*DiningTable, error) {
	var t DiningTable
	if err := r.db.First(&t, "id = ?", id).Error; err != nil { return nil, err }
	return &t, nil
}
func (r *Repository) Update(t *DiningTable) error { return r.db.Save(t).Error }
func (r *Repository) FindAvailable(bid uuid.UUID) ([]DiningTable, error) {
	var list []DiningTable
	err := r.db.Where("branch_id = ? AND status = ?", bid, "available").Find(&list).Error
	return list, err
}