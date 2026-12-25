package tables

import (
	"errors"

	"github.com/google/uuid"
)

type Service struct{ repo *Repository }
func NewService(r *Repository) *Service { return &Service{repo: r} }

func (s *Service) Create(t *DiningTable) error {
	if t.BranchID == uuid.Nil { return errors.New("branch_id required") }
	if t.TableNumber == "" { return errors.New("table_number required") }
	if t.Capacity <= 0 { return errors.New("capacity must be positive") }
	if t.Status == "" { t.Status = "available" }
	return s.repo.Create(t)
}
func (s *Service) List(bid uuid.UUID) ([]DiningTable, error) { return s.repo.FindAll(bid) }
func (s *Service) Get(id uuid.UUID) (*DiningTable, error) { return s.repo.FindByID(id) }
func (s *Service) Update(t *DiningTable) error { return s.repo.Update(t) }
func (s *Service) Available(bid uuid.UUID) ([]DiningTable, error) { return s.repo.FindAvailable(bid) }