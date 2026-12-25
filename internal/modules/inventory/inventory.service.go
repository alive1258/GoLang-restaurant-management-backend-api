package inventory

import (
	"errors"

	"github.com/google/uuid"
)

type Service struct{ repo *Repository }
func NewService(r *Repository) *Service { return &Service{repo: r} }

func (s *Service) CreateItem(i *InventoryItem) error {
	if i.BranchID == uuid.Nil { return errors.New("branch_id required") }
	if i.IngredientID == uuid.Nil { return errors.New("ingredient_id required") }
	return s.repo.CreateItem(i)
}
func (s *Service) List(bid uuid.UUID) ([]InventoryItem, error) { return s.repo.FindAll(bid) }
func (s *Service) Get(id uuid.UUID) (*InventoryItem, error) { return s.repo.FindByID(id) }
func (s *Service) LowStock(bid uuid.UUID) ([]InventoryItem, error) { return s.repo.LowStock(bid) }
func (s *Service) Adjust(itemID uuid.UUID, qty float64, mtype string, note string) error {
	if qty == 0 { return errors.New("quantity cannot be zero") }
	return s.repo.AdjustStock(itemID, qty, mtype, note)
}
func (s *Service) Movements(itemID uuid.UUID) ([]StockMovement, error) { return s.repo.Movements(itemID) }