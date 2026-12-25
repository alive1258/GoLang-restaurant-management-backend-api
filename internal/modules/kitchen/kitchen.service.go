package kitchen

import (
	"time"

	"github.com/google/uuid"
)

type Service struct{ repo *Repository }
func NewService(r *Repository) *Service { return &Service{repo: r} }

func (s *Service) List(bid uuid.UUID) ([]KitchenTicket, error) { return s.repo.FindTickets(bid) }
func (s *Service) Get(id uuid.UUID) (*KitchenTicket, error) { return s.repo.FindTicketByID(id) }
func (s *Service) Start(id uuid.UUID) error {
	_ = s.repo.UpdateTicketStatus(id, "preparing")
	return nil
}
func (s *Service) Ready(id uuid.UUID) error {
	now := time.Now()
	_ = s.repo.UpdateTicketStatus(id, "ready")
	_ = now
	return nil
}