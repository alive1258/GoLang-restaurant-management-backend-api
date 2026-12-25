package orders

import (
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/alive1258/restaurant-management-api/internal/models"
	"github.com/alive1258/restaurant-management-api/internal/modules/menu_items"
)

type Service struct {
	repo *Repository
	menuRepo *menu_items.Repository
}

func NewService(repo *Repository, menuRepo *menu_items.Repository) *Service {
	return &Service{repo: repo, menuRepo: menuRepo}
}

var validTransitions = map[string]map[string]bool{
	models.OrderStatusPending:    {models.OrderStatusConfirmed: true, models.OrderStatusCancelled: true},
	models.OrderStatusConfirmed:  {models.OrderStatusPreparing: true, models.OrderStatusCancelled: true},
	models.OrderStatusPreparing:  {models.OrderStatusReady: true},
	models.OrderStatusReady:      {models.OrderStatusServed: true},
	models.OrderStatusServed:     {models.OrderStatusCompleted: true},
}

func (s *Service) Create(req CreateOrderRequest, userID uuid.UUID) (*Order, error) {
	if req.BranchID == uuid.Nil { return nil, errors.New("branch_id required") }
	if len(req.Items) == 0 { return nil, errors.New("at least one item required") }

	// Calculate and validate
	var items []OrderItem
	var subtotal int64
	for _, it := range req.Items {
		mi, err := s.menuRepo.FindByID(it.MenuItemID)
		if err != nil { return nil, fmt.Errorf("menu item %s not found", it.MenuItemID) }
		if !mi.IsAvailable { return nil, fmt.Errorf("menu item %s unavailable", mi.Name) }
		if mi.BranchID != req.BranchID { return nil, errors.New("menu item does not belong to branch") }
		totalPrice := mi.Price * int64(it.Quantity)
		subtotal += totalPrice
		items = append(items, OrderItem{
			MenuItemID: it.MenuItemID, ItemName: mi.Name,
			Quantity: it.Quantity, UnitPrice: mi.Price, TotalPrice: totalPrice,
			Status: "pending", Notes: it.Notes,
		})
	}
	// Simple tax 5% (can be pulled from branch_settings)
	taxRate := int64(5)
	tax := subtotal * taxRate / 100
	total := subtotal + tax

	var order Order
	err := s.repo.DB().Transaction(func(tx *gorm.DB) error {
		order = Order{
			BranchID: req.BranchID, TableID: req.TableID, CustomerID: req.CustomerID,
			UserID: userID, OrderType: req.OrderType, Status: "pending",
			Subtotal: subtotal, Tax: tax, Total: total, Notes: req.Notes,
			OrderNumber: generateOrderNo(tx),
		}
		if err := tx.Create(&order).Error; err != nil { return err }
		for i := range items {
			items[i].OrderID = order.ID
			if err := tx.Create(&items[i]).Error; err != nil { return err }
		}
		h := &OrderStatusHistory{
			OrderID: order.ID, FromStatus: "", ToStatus: "pending", ChangedBy: &userID,
		}
		return tx.Create(h).Error
	})
	if err != nil { return nil, err }
	order.Items = items
	return &order, nil
}

func generateOrderNo(tx *gorm.DB) string {
	date := time.Now().Format("20060102")
	var count int64
	tx.Model(&Order{}).Where("DATE(created_at) = CURRENT_DATE").Count(&count)
	return fmt.Sprintf("ORD-%s-%04d", date, count+1)
}

func (s *Service) List(bid uuid.UUID, status string, limit, offset int) ([]Order, int64, error) {
	return s.repo.FindAll(bid, status, limit, offset)
}
func (s *Service) Get(id uuid.UUID) (*Order, error) { return s.repo.FindByID(id) }

func (s *Service) Transition(id uuid.UUID, to string, userID uuid.UUID) (*Order, error) {
	o, err := s.repo.FindByID(id)
	if err != nil { return nil, err }
	allowed, ok := validTransitions[o.Status]
	if !ok || !allowed[to] {
		return nil, fmt.Errorf("cannot transition %s -> %s", o.Status, to)
	}
	if err := s.repo.UpdateStatus(id, o.Status, to, userID); err != nil { return nil, err }
	o.Status = to
	if to == models.OrderStatusCompleted {
		now := time.Now()
		o.CompletedAt = &now
		s.repo.DB().Model(o).Update("completed_at", now)
	}
	return o, nil
}