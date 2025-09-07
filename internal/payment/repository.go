package payment

import (
	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(payment *Payment) error {
	return r.db.Create(payment).Error
}

func (r *Repository) GetByID(id uint) (*Payment, error) {
	var payment Payment
	err := r.db.Preload("Items").First(&payment, id).Error
	if err != nil {
		return nil, err
	}
	return &payment, nil
}

func (r *Repository) GetByOrderID(orderID string) (*Payment, error) {
	var payment Payment
	err := r.db.Preload("Items").Where("order_id = ?", orderID).First(&payment).Error
	if err != nil {
		return nil, err
	}
	return &payment, nil
}

func (r *Repository) Update(payment *Payment) error {
	return r.db.Save(payment).Error
}

func (r *Repository) List(filter PaymentFilter) (*PaymentListResponse, error) {
	var payments []Payment
	var total int64

	query := r.db.Model(&Payment{}).Preload("Items")

	// Filtreleri uygula
	if filter.Status != "" {
		query = query.Where("status = ?", filter.Status)
	}

	if filter.Method != "" {
		query = query.Where("method = ?", filter.Method)
	}

	if filter.UserID != "" {
		query = query.Where("user_id = ?", filter.UserID)
	}

	// Total count
	if err := query.Count(&total).Error; err != nil {
		return nil, err
	}

	// Pagination
	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.PageSize < 1 {
		filter.PageSize = 10
	}
	if filter.PageSize > 100 {
		filter.PageSize = 100
	}

	offset := (filter.Page - 1) * filter.PageSize
	if err := query.Offset(offset).Limit(filter.PageSize).Order("created_at DESC").Find(&payments).Error; err != nil {
		return nil, err
	}

	// Response'a dönüştür
	paymentResponses := make([]PaymentResponse, len(payments))
	for i, payment := range payments {
		paymentResponses[i] = PaymentResponse{
			ID:            payment.ID,
			OrderID:       payment.OrderID,
			Amount:        payment.Amount,
			Currency:      payment.Currency,
			Status:        payment.Status,
			Method:        payment.Method,
			TransactionID: payment.TransactionID,
			Items:         payment.Items,
			CreatedAt:     payment.CreatedAt,
		}
	}

	totalPages := int(total) / filter.PageSize
	if int(total)%filter.PageSize > 0 {
		totalPages++
	}

	return &PaymentListResponse{
		Payments:   paymentResponses,
		Total:      total,
		Page:       filter.Page,
		PageSize:   filter.PageSize,
		TotalPages: totalPages,
	}, nil
}

func (r *Repository) GetUserPayments(userID string, page, pageSize int) (*PaymentListResponse, error) {
	filter := PaymentFilter{
		UserID:   userID,
		Page:     page,
		PageSize: pageSize,
	}
	return r.List(filter)
}
