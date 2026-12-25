package categories

import (
	"errors"

	"github.com/google/uuid"
)

type Service struct{ repo *Repository }
func NewService(repo *Repository) *Service { return &Service{repo: repo} }

func (s *Service) Create(c *Category) error {
	if c.BranchID == uuid.Nil { return errors.New("branch_id required") }
	if c.Name == "" { return errors.New("name required") }
	return s.repo.Create(c)
}
func (s *Service) List(bid uuid.UUID) ([]Category, error) { return s.repo.FindAll(bid) }
func (s *Service) Get(id uuid.UUID) (*Category, error) { return s.repo.FindByID(id) }
func (s *Service) Update(c *Category) error { return s.repo.Update(c) }
func (s *Service) Delete(id uuid.UUID) error { return s.repo.Delete(id) }