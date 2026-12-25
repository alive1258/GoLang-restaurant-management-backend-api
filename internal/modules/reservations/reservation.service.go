package reservations

import (
	"errors"

	"github.com/google/uuid"
)

type Service struct{ repo *Repository }
func NewService(r *Repository) *Service { return &Service{repo: r} }

func (s *Service) Create(r *Reservation) error {
	if r.BranchID == uuid.Nil || r.TableID == uuid.Nil || r.CustomerID == uuid.Nil {
		return errors.New("branch_id, table_id and customer_id required")
	}
	if r.GuestCount <= 0 { return errors.New("guest_count must be positive") }
	if r.ReservedAt.IsZero() { return errors.New("reserved_at required") }
	r.Status = "pending"
	return s.repo.Create(r)
}
func (s *Service) List(bid uuid.UUID) ([]Reservation, error) { return s.repo.FindAll(bid) }
func (s *Service) Get(id uuid.UUID) (*Reservation, error) { return s.repo.FindByID(id) }
func (s *Service) Confirm(id uuid.UUID) (*Reservation, error) {
	res, err := s.repo.FindByID(id)
	if err != nil { return nil, err }
	res.Status = "confirmed"
	return res, s.repo.Update(res)
}
func (s *Service) Cancel(id uuid.UUID) (*Reservation, error) {
	res, err := s.repo.FindByID(id)
	if err != nil { return nil, err }
	res.Status = "cancelled"
	return res, s.repo.Update(res)
}