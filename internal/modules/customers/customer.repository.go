package customers

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Repository struct{ db *gorm.DB }
func NewRepository(db *gorm.DB) *Repository { return &Repository{db: db} }
func (r *Repository) Create(c *Customer) error { return r.db.Create(c).Error }
func (r *Repository) FindAll() ([]Customer, error) {
	var list []Customer
	err := r.db.Order("created_at DESC").Find(&list).Error
	return list, err
}
func (r *Repository) FindByID(id uuid.UUID) (*Customer, error) {
	var c Customer
	if err := r.db.First(&c, "id = ?", id).Error; err != nil { return nil, err }
	return &c, nil
}
func (r *Repository) Update(c *Customer) error { return r.db.Save(c).Error }