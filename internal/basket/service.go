package basket

import (
	"context"
	"encoding/json"
	"fmt"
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
	httpClient   *http.Client
}

func NewService(repo *Repository, redis *redis.Client) *Service {
	productURL := os.Getenv("PRODUCT_SERVICE_URL")
	if productURL == "" {
		productURL = "http://localhost:8081"
	}

	return &Service{
		repo:       repo,
		redis:      redis,
		productURL: productURL,
		httpClient: &http.Client{Timeout: 10 * time.Second},
	}
}

func (s *Service) GetBasket(userID string) (*BasketResponse, error) {
	// Cache'den kontrol et
	cacheKey := fmt.Sprintf("basket:%s", userID)
	ctx := context.Background()

	cached, err := s.redis.Get(ctx, cacheKey).Result()
	if err == nil {
		var response BasketResponse
		if json.Unmarshal([]byte(cached), &response) == nil {
			return &response, nil
		}
	}

	// Cache'de yoksa veritabanından al
	basket, err := s.repo.GetByUserID(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get basket: %w", err)
	}

	response := s.buildBasketResponse(basket)

	// Cache'e kaydet (5 dakika)
	if responseJSON, err := json.Marshal(response); err == nil {
		s.redis.Set(ctx, cacheKey, responseJSON, 5*time.Minute)
	}

	return response, nil
}

func (s *Service) AddItem(userID string, req AddItemRequest) (*BasketResponse, error) {
	// Ürün bilgilerini product service'ten al
	product, err := s.getProductFromService(req.ProductID)
	if err != nil {
		return nil, fmt.Errorf("failed to get product: %w", err)
	}

	if !product.IsActive {
		return nil, fmt.Errorf("product is not active")
	}

	if product.Stock < req.Quantity {
		return nil, fmt.Errorf("insufficient stock")
	}

	// Sepeti al
	basket, err := s.repo.GetByUserID(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get basket: %w", err)
	}

	// Item oluştur
	item := &BasketItem{
		ProductID: req.ProductID,
		Quantity:  req.Quantity,
		Price:     product.Price,
		Subtotal:  float64(req.Quantity) * product.Price,
	}

	// Item'ı ekle
	if err := s.repo.AddItem(basket.ID, item); err != nil {
		return nil, fmt.Errorf("failed to add item: %w", err)
	}

	// Total'ı güncelle
	if err := s.updateBasketTotal(basket.ID); err != nil {
		return nil, fmt.Errorf("failed to update total: %w", err)
	}

	// Cache'i temizle
	s.clearBasketCache(userID)

	return s.GetBasket(userID)
}

func (s *Service) UpdateItem(userID string, productID uint, req UpdateItemRequest) (*BasketResponse, error) {
	// Ürün bilgilerini kontrol et
	product, err := s.getProductFromService(productID)
	if err != nil {
		return nil, fmt.Errorf("failed to get product: %w", err)
	}

	if product.Stock < req.Quantity {
		return nil, fmt.Errorf("insufficient stock")
	}

	// Sepeti al
	basket, err := s.repo.GetByUserID(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get basket: %w", err)
	}

	// Item'ı güncelle
	if err := s.repo.UpdateItem(basket.ID, productID, req.Quantity); err != nil {
		return nil, fmt.Errorf("failed to update item: %w", err)
	}

	// Total'ı güncelle
	if err := s.updateBasketTotal(basket.ID); err != nil {
		return nil, fmt.Errorf("failed to update total: %w", err)
	}

	// Cache'i temizle
	s.clearBasketCache(userID)

	return s.GetBasket(userID)
}

func (s *Service) RemoveItem(userID string, productID uint) (*BasketResponse, error) {
	// Sepeti al
	basket, err := s.repo.GetByUserID(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get basket: %w", err)
	}

	// Item'ı sil
	if err := s.repo.RemoveItem(basket.ID, productID); err != nil {
		return nil, fmt.Errorf("failed to remove item: %w", err)
	}

	// Total'ı güncelle
	if err := s.updateBasketTotal(basket.ID); err != nil {
		return nil, fmt.Errorf("failed to update total: %w", err)
	}

	// Cache'i temizle
	s.clearBasketCache(userID)

	return s.GetBasket(userID)
}

func (s *Service) ClearBasket(userID string) error {
	// Sepeti al
	basket, err := s.repo.GetByUserID(userID)
	if err != nil {
		return fmt.Errorf("failed to get basket: %w", err)
	}

	// Sepeti temizle
	if err := s.repo.ClearBasket(basket.ID); err != nil {
		return fmt.Errorf("failed to clear basket: %w", err)
	}

	// Cache'i temizle
	s.clearBasketCache(userID)

	return nil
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

func (s *Service) updateBasketTotal(basketID uint) error {
	total, err := s.repo.CalculateTotal(basketID)
	if err != nil {
		return err
	}

	return s.repo.UpdateBasket(&Basket{ID: basketID, Total: total})
}

func (s *Service) buildBasketResponse(basket *Basket) *BasketResponse {
	items := make([]BasketItemDetail, len(basket.Items))
	
	for i, item := range basket.Items {
		// Product bilgilerini service'ten al
		product, err := s.getProductFromService(item.ProductID)
		productName := "Unknown Product"
		imageURL := ""
		
		if err == nil {
			productName = product.Name
			imageURL = product.ImageURL
		} else {
			logrus.Warnf("Failed to get product %d: %v", item.ProductID, err)
		}

		items[i] = BasketItemDetail{
			ID:          item.ID,
			ProductID:   item.ProductID,
			ProductName: productName,
			Price:       item.Price,
			Quantity:    item.Quantity,
			Subtotal:    item.Subtotal,
			ImageURL:    imageURL,
		}
	}

	return &BasketResponse{
		ID:    basket.ID,
		Items: items,
		Total: basket.Total,
	}
}

func (s *Service) clearBasketCache(userID string) {
	ctx := context.Background()
	cacheKey := fmt.Sprintf("basket:%s", userID)
	s.redis.Del(ctx, cacheKey)
}
