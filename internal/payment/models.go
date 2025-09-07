package payment

import (
	"time"

	"gorm.io/gorm"
)

type PaymentStatus string

const (
	PaymentStatusPending   PaymentStatus = "pending"
	PaymentStatusSuccess   PaymentStatus = "success"
	PaymentStatusFailed    PaymentStatus = "failed"
	PaymentStatusCancelled PaymentStatus = "cancelled"
	PaymentStatusRefunded  PaymentStatus = "refunded"
)

type PaymentMethod string

const (
	PaymentMethodCard   PaymentMethod = "card"
	PaymentMethodPaypal PaymentMethod = "paypal"
	PaymentMethodBank   PaymentMethod = "bank_transfer"
)

type Payment struct {
	ID               uint           `json:"id" gorm:"primaryKey"`
	UserID           string         `json:"user_id" gorm:"not null;size:255;index"`
	OrderID          string         `json:"order_id" gorm:"not null;size:255;uniqueIndex"`
	Amount           float64        `json:"amount" gorm:"not null"`
	Currency         string         `json:"currency" gorm:"not null;size:3;default:'USD'"`
	Status           PaymentStatus  `json:"status" gorm:"not null;default:'pending'"`
	Method           PaymentMethod  `json:"method" gorm:"not null"`
	TransactionID    string         `json:"transaction_id" gorm:"size:255"`
	ProviderResponse string         `json:"provider_response" gorm:"type:text"`
	Items            []PaymentItem  `json:"items" gorm:"foreignKey:PaymentID;constraint:OnDelete:CASCADE"`
	CreatedAt        time.Time      `json:"created_at"`
	UpdatedAt        time.Time      `json:"updated_at"`
	DeletedAt        gorm.DeletedAt `json:"-" gorm:"index"`
}

type PaymentItem struct {
	ID        uint    `json:"id" gorm:"primaryKey"`
	PaymentID uint    `json:"payment_id" gorm:"not null;index"`
	ProductID uint    `json:"product_id" gorm:"not null"`
	Quantity  int     `json:"quantity" gorm:"not null"`
	UnitPrice float64 `json:"unit_price" gorm:"not null"`
	Total     float64 `json:"total" gorm:"not null"`
}

type CreatePaymentRequest struct {
	Items  []PaymentItemRequest `json:"items" binding:"required,min=1"`
	Method PaymentMethod        `json:"method" binding:"required"`
}

type PaymentItemRequest struct {
	ProductID uint `json:"product_id" binding:"required"`
	Quantity  int  `json:"quantity" binding:"required,min=1"`
}

type ProcessPaymentRequest struct {
	CardNumber string `json:"card_number,omitempty" binding:"omitempty,len=16"`
	ExpiryDate string `json:"expiry_date,omitempty" binding:"omitempty,len=5"`
	CVV        string `json:"cvv,omitempty" binding:"omitempty,len=3"`
	CardHolder string `json:"card_holder,omitempty"`
}

type PaymentResponse struct {
	ID            uint           `json:"id"`
	OrderID       string         `json:"order_id"`
	Amount        float64        `json:"amount"`
	Currency      string         `json:"currency"`
	Status        PaymentStatus  `json:"status"`
	Method        PaymentMethod  `json:"method"`
	TransactionID string         `json:"transaction_id"`
	Items         []PaymentItem  `json:"items"`
	CreatedAt     time.Time      `json:"created_at"`
}

type PaymentListResponse struct {
	Payments   []PaymentResponse `json:"payments"`
	Total      int64             `json:"total"`
	Page       int               `json:"page"`
	PageSize   int               `json:"page_size"`
	TotalPages int               `json:"total_pages"`
}

type PaymentFilter struct {
	Status   PaymentStatus `json:"status"`
	Method   PaymentMethod `json:"method"`
	UserID   string        `json:"user_id"`
	Page     int           `json:"page"`
	PageSize int           `json:"page_size"`
}

// Basket service'ten gelen response
type BasketItem struct {
	ProductID uint    `json:"product_id"`
	Quantity  int     `json:"quantity"`
	Price     float64 `json:"price"`
	Subtotal  float64 `json:"subtotal"`
}

type BasketResponse struct {
	ID    uint         `json:"id"`
	Items []BasketItem `json:"items"`
	Total float64      `json:"total"`
}

// Product service response
type ProductResponse struct {
	ID    uint    `json:"id"`
	Name  string  `json:"name"`
	Price float64 `json:"price"`
	Stock int     `json:"stock"`
}
