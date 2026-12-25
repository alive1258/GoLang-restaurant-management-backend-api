package customers

import (
	"errors"

	"github.com/google/uuid"
)

type Service struct{ repo *Repository }
func NewService(r *Repository) *Service { return &Service{repo: r} }

func (s *Service) Create(c *Customer) error {
	if c.FullName == "" { return errors.New("full_name required") }
	if c.Phone == "" { return errors.New("phone required") }
	return s.repo.Create(c)
}
func (s *Service) List() ([]Customer, error) { return s.repo.FindAll() }
func (s *Service) Get(id uuid.UUID) (*Customer, error) { return s.repo.FindByID(id) }
func (s *Service) Update(c *Customer) error { return s.repo.Update(c) }