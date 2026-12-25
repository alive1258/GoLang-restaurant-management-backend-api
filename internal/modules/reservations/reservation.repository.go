package reservations

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Repository struct{ db *gorm.DB }
func NewRepository(db *gorm.DB) *Repository { return &Repository{db: db} }
func (r *Repository) Create(res *Reservation) error { return r.db.Create(res).Error }
func (r *Repository) FindAll(bid uuid.UUID) ([]Reservation, error) {
	var list []Reservation
	err := r.db.Where("branch_id = ?", bid).Order("reserved_at DESC").Find(&list).Error
	return list, err
}
func (r *Repository) FindByID(id uuid.UUID) (*Reservation, error) {
	var res Reservation
	if err := r.db.First(&res, "id = ?", id).Error; err != nil { return nil, err }
	return &res, nil
}
func (r *Repository) Update(res *Reservation) error { return r.db.Save(res).Error }