package customers

import "github.com/alive1258/restaurant-management-api/internal/models"

type Customer struct {
	models.BaseModel
	FullName string `gorm:"size:150;not null" json:"full_name"`
	Email    string `gorm:"size:150" json:"email"`
	Phone    string `gorm:"size:30;not null;uniqueIndex" json:"phone"`
	Notes    string `gorm:"type:text" json:"notes"`
}