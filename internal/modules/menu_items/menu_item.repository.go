package menu_items

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Repository struct{ db *gorm.DB }
func NewRepository(db *gorm.DB) *Repository { return &Repository{db: db} }

func (r *Repository) Create(item *MenuItem) error { return r.db.Create(item).Error }
func (r *Repository) FindByID(id uuid.UUID) (*MenuItem, error) {
	var item MenuItem
	if err := r.db.First(&item, "id = ?", id).Error; err != nil { return nil, err }
	return &item, nil
}
func (r *Repository) FindAll(branchID uuid.UUID) ([]MenuItem, error) {
	var list []MenuItem
	err := r.db.Where("branch_id = ?", branchID).Order("created_at DESC").Find(&list).Error
	return list, err
}
func (r *Repository) Update(item *MenuItem) error { return r.db.Save(item).Error }
func (r *Repository) Delete(id uuid.UUID) error { return r.db.Delete(&MenuItem{}, "id = ?", id).Error }