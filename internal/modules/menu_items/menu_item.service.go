package menu_items

import (
	"errors"

	"github.com/google/uuid"
)

type Service struct{ repo *Repository }
func NewService(repo *Repository) *Service { return &Service{repo: repo} }

func (s *Service) Create(item *MenuItem) error {
	if item.Name == "" { return errors.New("name required") }
	if item.Price <= 0 { return errors.New("price must be greater than zero") }
	if item.BranchID == uuid.Nil || item.CategoryID == uuid.Nil { return errors.New("branch and category required") }
	return s.repo.Create(item)
}
func (s *Service) GetByID(id uuid.UUID) (*MenuItem, error) { return s.repo.FindByID(id) }
func (s *Service) GetAll(bid uuid.UUID) ([]MenuItem, error) { return s.repo.FindAll(bid) }
func (s *Service) Update(item *MenuItem) error { return s.repo.Update(item) }
func (s *Service) Delete(id uuid.UUID) error { return s.repo.Delete(id) }