package categories

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Repository struct{ db *gorm.DB }
func NewRepository(db *gorm.DB) *Repository { return &Repository{db: db} }
func (r *Repository) Create(c *Category) error { return r.db.Create(c).Error }
func (r *Repository) FindAll(branchID uuid.UUID) ([]Category, error) {
	var list []Category
	err := r.db.Where("branch_id = ?", branchID).Order("sort_order ASC").Find(&list).Error
	return list, err
}
func (r *Repository) FindByID(id uuid.UUID) (*Category, error) {
	var c Category
	if err := r.db.First(&c, "id = ?", id).Error; err != nil { return nil, err }
	return &c, nil
}
func (r *Repository) Update(c *Category) error { return r.db.Save(c).Error }
func (r *Repository) Delete(id uuid.UUID) error { return r.db.Delete(&Category{}, "id = ?", id).Error }