package reports

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Repository struct{ db *gorm.DB }
func NewRepository(db *gorm.DB) *Repository { return &Repository{db: db} }

type SalesSummary struct {
	TotalSales     int64 `json:"total_sales"`
	TotalOrders    int64 `json:"total_orders"`
	AverageTicket  int64 `json:"average_ticket"`
}

func (r *Repository) Dashboard(bid uuid.UUID) (*SalesSummary, error) {
	var s SalesSummary
	err := r.db.Table("orders").
		Select("COALESCE(SUM(total),0) as total_sales, COUNT(*) as total_orders").
		Where("branch_id = ? AND status = 'completed'", bid).Scan(&s).Error
	if s.TotalOrders > 0 { s.AverageTicket = s.TotalSales / s.TotalOrders }
	return &s, err
}

func (r *Repository) Sales(bid uuid.UUID, start, end time.Time) (int64, error) {
	var sum int64
	err := r.db.Table("orders").
		Select("COALESCE(SUM(total),0)").
		Where("branch_id = ? AND status = 'completed' AND created_at BETWEEN ? AND ?", bid, start, end).
		Scan(&sum).Error
	return sum, err
}