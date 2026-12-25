package payments

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Repository struct{ db *gorm.DB }
func NewRepository(db *gorm.DB) *Repository { return &Repository{db: db} }
func (r *Repository) Create(p *Payment) error { return r.db.Create(p).Error }
func (r *Repository) FindByID(id uuid.UUID) (*Payment, error) {
	var p Payment
	if err := r.db.First(&p, "id = ?", id).Error; err != nil { return nil, err }
	return &p, nil
}
func (r *Repository) FindAll() ([]Payment, error) {
	var list []Payment
	err := r.db.Order("created_at DESC").Find(&list).Error
	return list, err
}
func (r *Repository) FindByIdempotencyKey(k string) (*Payment, error) {
	var p Payment
	if err := r.db.Where("idempotency_key = ?", k).First(&p).Error; err != nil { return nil, err }
	return &p, nil
}