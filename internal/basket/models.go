package basket

import (
	"time"

	"gorm.io/gorm"
)

type Basket struct {
	ID        uint           `json:"id" gorm:"primaryKey"`
	UserID    string         `json:"user_id" gorm:"not null;size:255;index"`
	Items     []BasketItem   `json:"items" gorm:"foreignKey:BasketID;constraint:OnDelete:CASCADE"`
	Total     float64        `json:"total" gorm:"not null;default:0"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`
}

type BasketItem struct {
	ID        uint           `json:"id" gorm:"primaryKey"`
	BasketID  uint           `json:"basket_id" gorm:"not null;index"`
	ProductID uint           `json:"product_id" gorm:"not null"`
	Quantity  int            `json:"quantity" gorm:"not null;default:1"`
	Price     float64        `json:"price" gorm:"not null"`
	Subtotal  float64        `json:"subtotal" gorm:"not null"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`
}

type AddItemRequest struct {
	ProductID uint `json:"product_id" binding:"required"`
	Quantity  int  `json:"quantity" binding:"required,min=1"`
}

type UpdateItemRequest struct {
	Quantity int `json:"quantity" binding:"required,min=1"`
}

type BasketResponse struct {
	ID    uint               `json:"id"`
	Items []BasketItemDetail `json:"items"`
	Total float64            `json:"total"`
}

type BasketItemDetail struct {
	ID          uint    `json:"id"`
	ProductID   uint    `json:"product_id"`
	ProductName string  `json:"product_name"`
	Price       float64 `json:"price"`
	Quantity    int     `json:"quantity"`
	Subtotal    float64 `json:"subtotal"`
	ImageURL    string  `json:"image_url"`
}

// Product service'ten gelen response için
type ProductResponse struct {
	ID       uint    `json:"id"`
	Name     string  `json:"name"`
	Price    float64 `json:"price"`
	Stock    int     `json:"stock"`
	ImageURL string  `json:"image_url"`
	IsActive bool    `json:"is_active"`
}
