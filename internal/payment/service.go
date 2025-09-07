package payment

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"os"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/sirupsen/logrus"
)

type Service struct {
	repo         *Repository
	redis        *redis.Client
	productURL   string
	basketURL    string
	httpClient   *http.Client
}

func NewService(repo *Repository, redis *redis.Client) *Service {
	productURL := os.Getenv("PRODUCT_SERVICE_URL")
	if productURL == "" {
		productURL = "http://localhost:8081"
	}

	basketURL := os.Getenv("BASKET_SERVICE_URL")
	if basketURL == "" {
		basketURL = "http://localhost:8082"
	}

	return &Service{
		repo:       repo,
		redis:      redis,
		productURL: productURL,
		basketURL:  basketURL,
		httpClient: &http.Client{Timeout: 10 * time.Second},
	}
}

func (s *Service) CreatePayment(userID string, req CreatePaymentRequest) (*PaymentResponse, error) {
	// Order ID oluştur
	orderID := s.generateOrderID()

	// Payment oluştur
	payment := &Payment{
		UserID:   userID,
		OrderID:  orderID,
		Amount:   0, // Hesaplanacak
		Currency: "USD",
		Status:   PaymentStatusPending,
		Method:   req.Method,
	}

	var totalAmount float64
	items := make([]PaymentItem, len(req.Items))

	// Her item için ürün bilgilerini al ve toplam tutarı hesapla
	for i, itemReq := range req.Items {
		product, err := s.getProductFromService(itemReq.ProductID)
		if err != nil {
			return nil, fmt.Errorf("failed to get product %d: %w", itemReq.ProductID, err)
		}

		// Stok kontrolü
		if product.Stock < itemReq.Quantity {
			return nil, fmt.Errorf("insufficient stock for product %d", itemReq.ProductID)
		}

		itemTotal := product.Price * float64(itemReq.Quantity)
		totalAmount += itemTotal

		items[i] = PaymentItem{
			ProductID: itemReq.ProductID,
			Quantity:  itemReq.Quantity,
			UnitPrice: product.Price,
			Total:     itemTotal,
		}
	}

	payment.Amount = totalAmount
	payment.Items = items

	// Payment'ı kaydet
	if err := s.repo.Create(payment); err != nil {
		return nil, fmt.Errorf("failed to create payment: %w", err)
	}

	return &PaymentResponse{
		ID:            payment.ID,
		OrderID:       payment.OrderID,
		Amount:        payment.Amount,
		Currency:      payment.Currency,
		Status:        payment.Status,
		Method:        payment.Method,
		TransactionID: payment.TransactionID,
		Items:         payment.Items,
		CreatedAt:     payment.CreatedAt,
	}, nil
}

func (s *Service) CreatePaymentFromBasket(userID string, method PaymentMethod, authToken string) (*PaymentResponse, error) {
	// Kullanıcının sepetini al
	basket, err := s.getBasketFromService(userID, authToken)
	if err != nil {
		return nil, fmt.Errorf("failed to get basket: %w", err)
	}

	if len(basket.Items) == 0 {
		return nil, fmt.Errorf("basket is empty")
	}

	// Sepetteki itemları payment item'lara dönüştür
	var paymentItems []PaymentItemRequest
	for _, item := range basket.Items {
		paymentItems = append(paymentItems, PaymentItemRequest{
			ProductID: item.ProductID,
			Quantity:  item.Quantity,
		})
	}

	// Payment oluştur
	payment, err := s.CreatePayment(userID, CreatePaymentRequest{
		Items:  paymentItems,
		Method: method,
	})

	if err != nil {
		return nil, err
	}

	// Sepeti temizle (ödeme başarılı olursa)
	if err := s.clearBasket(userID, authToken); err != nil {
		logrus.Warnf("Failed to clear basket after payment creation: %v", err)
	}

	return payment, nil
}

func (s *Service) ProcessPayment(orderID string, req ProcessPaymentRequest) (*PaymentResponse, error) {
	// Payment'ı al
	payment, err := s.repo.GetByOrderID(orderID)
	if err != nil {
		return nil, fmt.Errorf("payment not found: %w", err)
	}

	if payment.Status != PaymentStatusPending {
		return nil, fmt.Errorf("payment is not in pending status")
	}

	// Gerçek bir payment provider entegrasyonu burada olacak
	// Şimdilik mock implementation
	success, transactionID := s.mockPaymentProcess(payment.Method, req)

	if success {
		payment.Status = PaymentStatusSuccess
		payment.TransactionID = transactionID
		payment.ProviderResponse = "Payment successful"

		// Stokları güncelle
		if err := s.updateProductStocks(payment.Items); err != nil {
			logrus.Errorf("Failed to update product stocks: %v", err)
		}
	} else {
		payment.Status = PaymentStatusFailed
		payment.ProviderResponse = "Payment failed"
	}

	// Payment'ı güncelle
	if err := s.repo.Update(payment); err != nil {
		return nil, fmt.Errorf("failed to update payment: %w", err)
	}

	return &PaymentResponse{
		ID:            payment.ID,
		OrderID:       payment.OrderID,
		Amount:        payment.Amount,
		Currency:      payment.Currency,
		Status:        payment.Status,
		Method:        payment.Method,
		TransactionID: payment.TransactionID,
		Items:         payment.Items,
		CreatedAt:     payment.CreatedAt,
	}, nil
}

func (s *Service) GetPayment(id uint) (*PaymentResponse, error) {
	payment, err := s.repo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("payment not found: %w", err)
	}

	return &PaymentResponse{
		ID:            payment.ID,
		OrderID:       payment.OrderID,
		Amount:        payment.Amount,
		Currency:      payment.Currency,
		Status:        payment.Status,
		Method:        payment.Method,
		TransactionID: payment.TransactionID,
		Items:         payment.Items,
		CreatedAt:     payment.CreatedAt,
	}, nil
}

func (s *Service) GetPaymentByOrderID(orderID string) (*PaymentResponse, error) {
	payment, err := s.repo.GetByOrderID(orderID)
	if err != nil {
		return nil, fmt.Errorf("payment not found: %w", err)
	}

	return &PaymentResponse{
		ID:            payment.ID,
		OrderID:       payment.OrderID,
		Amount:        payment.Amount,
		Currency:      payment.Currency,
		Status:        payment.Status,
		Method:        payment.Method,
		TransactionID: payment.TransactionID,
		Items:         payment.Items,
		CreatedAt:     payment.CreatedAt,
	}, nil
}

func (s *Service) ListPayments(filter PaymentFilter) (*PaymentListResponse, error) {
	return s.repo.List(filter)
}

func (s *Service) GetUserPayments(userID string, page, pageSize int) (*PaymentListResponse, error) {
	return s.repo.GetUserPayments(userID, page, pageSize)
}

func (s *Service) getProductFromService(productID uint) (*ProductResponse, error) {
	url := fmt.Sprintf("%s/v1/products/%d", s.productURL, productID)
	
	resp, err := s.httpClient.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("product service returned status %d", resp.StatusCode)
	}

	var response struct {
		Data ProductResponse `json:"data"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return nil, err
	}

	return &response.Data, nil
}

func (s *Service) getBasketFromService(userID, authToken string) (*BasketResponse, error) {
	url := fmt.Sprintf("%s/v1/basket", s.basketURL)
	
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+authToken)

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("basket service returned status %d", resp.StatusCode)
	}

	var response struct {
		Data BasketResponse `json:"data"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return nil, err
	}

	return &response.Data, nil
}

func (s *Service) clearBasket(userID, authToken string) error {
	url := fmt.Sprintf("%s/v1/basket", s.basketURL)
	
	req, err := http.NewRequest("DELETE", url, nil)
	if err != nil {
		return err
	}

	req.Header.Set("Authorization", "Bearer "+authToken)

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("basket service returned status %d", resp.StatusCode)
	}

	return nil
}

func (s *Service) updateProductStocks(items []PaymentItem) error {
	for _, item := range items {
		// Product service'e stock update isteği gönder
		// Şimdilik basit implementation
		logrus.Infof("Updating stock for product %d, quantity: -%d", item.ProductID, item.Quantity)
	}
	return nil
}

func (s *Service) generateOrderID() string {
	timestamp := time.Now().Unix()
	randomNum := rand.Intn(10000)
	return fmt.Sprintf("ORDER_%d_%d", timestamp, randomNum)
}

func (s *Service) mockPaymentProcess(method PaymentMethod, req ProcessPaymentRequest) (bool, string) {
	// Mock payment process - %90 başarı oranı
	rand.Seed(time.Now().UnixNano())
	success := rand.Intn(10) < 9

	var transactionID string
	if success {
		transactionID = fmt.Sprintf("TXN_%d_%d", time.Now().Unix(), rand.Intn(100000))
	}

	// Gerçek implementasyonda burada kredi kartı, PayPal vs. entegrasyonu olacak
	time.Sleep(1 * time.Second) // Payment processing simulation

	return success, transactionID
}
