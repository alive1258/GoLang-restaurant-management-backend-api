package restaurants

import (
	"errors"

	"github.com/google/uuid"
)

type Service struct{ repo *Repository }

func NewService(repo *Repository) *Service { return &Service{repo: repo} }

func (s *Service) CreateRestaurant(r *Restaurant) error {
	if r.Name == "" { return errors.New("name is required") }
	if r.Slug == "" { return errors.New("slug is required") }
	return s.repo.CreateRestaurant(r)
}
func (s *Service) ListRestaurants() ([]Restaurant, error) { return s.repo.FindRestaurants() }
func (s *Service) GetRestaurant(id uuid.UUID) (*Restaurant, error) { return s.repo.FindRestaurantByID(id) }
func (s *Service) UpdateRestaurant(r *Restaurant) error { return s.repo.UpdateRestaurant(r) }

func (s *Service) CreateBranch(b *Branch) error {
	if b.RestaurantID == uuid.Nil { return errors.New("restaurant_id is required") }
	if b.Name == "" { return errors.New("name is required") }
	return s.repo.CreateBranch(b)
}
func (s *Service) ListBranches(rid uuid.UUID) ([]Branch, error) { return s.repo.FindBranches(rid) }
func (s *Service) GetBranch(id uuid.UUID) (*Branch, error) { return s.repo.FindBranchByID(id) }
func (s *Service) UpdateBranch(b *Branch) error { return s.repo.UpdateBranch(b) }