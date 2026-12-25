package payments

import (
	"errors"

	"github.com/google/uuid"
)

type Service struct{ repo *Repository }
func NewService(r *Repository) *Service { return &Service{repo: r} }

func (s *Service) Create(p *Payment, idemKey string) (*Payment, error) {
	if p.OrderID == uuid.Nil { return nil, errors.New("order_id required") }
	if p.Amount <= 0 { return nil, errors.New("amount must be positive") }
	if idemKey != "" {
		if existing, err := s.repo.FindByIdempotencyKey(idemKey); err == nil {
			return existing, nil
		}
		p.IdempotencyKey = idemKey
	}
	p.Status = "completed"
	if err := s.repo.Create(p); err != nil { return nil, err }
	return p, nil
}
func (s *Service) List() ([]Payment, error) { return s.repo.FindAll() }
func (s *Service) Get(id uuid.UUID) (*Payment, error) { return s.repo.FindByID(id) }