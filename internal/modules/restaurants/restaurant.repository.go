package restaurants

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Repository struct{ db *gorm.DB }

func NewRepository(db *gorm.DB) *Repository { return &Repository{db: db} }

func (r *Repository) CreateRestaurant(rst *Restaurant) error { return r.db.Create(rst).Error }
func (r *Repository) FindRestaurants() ([]Restaurant, error) {
	var list []Restaurant
	err := r.db.Find(&list).Error
	return list, err
}
func (r *Repository) FindRestaurantByID(id uuid.UUID) (*Restaurant, error) {
	var r1 Restaurant
	if err := r.db.First(&r1, "id = ?", id).Error; err != nil { return nil, err }
	return &r1, nil
}
func (r *Repository) UpdateRestaurant(r1 *Restaurant) error { return r.db.Save(r1).Error }

func (r *Repository) CreateBranch(b *Branch) error { return r.db.Create(b).Error }
func (r *Repository) FindBranches(rid uuid.UUID) ([]Branch, error) {
	var list []Branch
	err := r.db.Where("restaurant_id = ?", rid).Find(&list).Error
	return list, err
}
func (r *Repository) FindBranchByID(id uuid.UUID) (*Branch, error) {
	var b Branch
	if err := r.db.First(&b, "id = ?", id).Error; err != nil { return nil, err }
	return &b, nil
}
func (r *Repository) UpdateBranch(b *Branch) error { return r.db.Save(b).Error }