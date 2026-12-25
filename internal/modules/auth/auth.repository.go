package auth

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository { return &Repository{db: db} }

type User struct {
	ID           uuid.UUID `gorm:"type:uuid;primaryKey"`
	CreatedAt    time.Time
	UpdatedAt    time.Time
	DeletedAt    gorm.DeletedAt
	Email        string
	PasswordHash string
	FullName     string
	Phone        string
	IsActive     bool
	RestaurantID *uuid.UUID
	BranchID     *uuid.UUID
}

func (User) TableName() string { return "users" }

func (r *Repository) CreateUser(u *User) error { return r.db.Create(u).Error }

func (r *Repository) FindByEmail(email string) (*User, error) {
	var u User
	if err := r.db.Where("email = ?", email).First(&u).Error; err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *Repository) FindByID(id uuid.UUID) (*User, error) {
	var u User
	if err := r.db.First(&u, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *Repository) SaveRefreshToken(rt *RefreshToken) error {
	return r.db.Create(rt).Error
}

func (r *Repository) FindRefreshToken(tokenHash string) (*RefreshToken, error) {
	var rt RefreshToken
	if err := r.db.Where("token_hash = ? AND revoked = false", tokenHash).First(&rt).Error; err != nil {
		return nil, err
	}
	return &rt, nil
}

func (r *Repository) RevokeRefreshToken(tokenHash string) error {
	return r.db.Model(&RefreshToken{}).Where("token_hash = ?", tokenHash).Update("revoked", true).Error
}