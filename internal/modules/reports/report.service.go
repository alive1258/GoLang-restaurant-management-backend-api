package reports

import (
	"time"

	"github.com/google/uuid"
)

type Service struct{ repo *Repository }
func NewService(r *Repository) *Service { return &Service{repo: r} }

func (s *Service) Dashboard(bid uuid.UUID) (*SalesSummary, error) { return s.repo.Dashboard(bid) }
func (s *Service) Sales(bid uuid.UUID, start, end time.Time) (int64, error) {
	return s.repo.Sales(bid, start, end)
}