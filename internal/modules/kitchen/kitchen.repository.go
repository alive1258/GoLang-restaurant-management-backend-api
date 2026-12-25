package kitchen

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Repository struct{ db *gorm.DB }
func NewRepository(db *gorm.DB) *Repository { return &Repository{db: db} }

func (r *Repository) FindTickets(bid uuid.UUID) ([]KitchenTicket, error) {
	var list []KitchenTicket
	err := r.db.Where("branch_id = ?", bid).Order("created_at DESC").Find(&list).Error
	return list, err
}
func (r *Repository) FindTicketByID(id uuid.UUID) (*KitchenTicket, error) {
	var t KitchenTicket
	if err := r.db.First(&t, "id = ?", id).Error; err != nil { return nil, err }
	return &t, nil
}
func (r *Repository) UpdateTicketStatus(id uuid.UUID, status string) error {
	return r.db.Model(&KitchenTicket{}).Where("id = ?", id).Update("status", status).Error
}