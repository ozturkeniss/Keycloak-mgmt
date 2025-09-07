package product

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/sirupsen/logrus"
)

type Service struct {
	repo  *Repository
	redis *redis.Client
}

func NewService(repo *Repository, redis *redis.Client) *Service {
	return &Service{
		repo:  repo,
		redis: redis,
	}
}

func (s *Service) CreateProduct(req CreateProductRequest) (*Product, error) {
	product := &Product{
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		Stock:       req.Stock,
		Category:    req.Category,
		ImageURL:    req.ImageURL,
		IsActive:    true,
	}

	if err := s.repo.Create(product); err != nil {
		return nil, fmt.Errorf("failed to create product: %w", err)
	}

	// Cache'i temizle
	s.clearCache()

	return product, nil
}

func (s *Service) GetProduct(id uint) (*Product, error) {
	// Önce cache'den kontrol et
	cacheKey := fmt.Sprintf("product:%d", id)
	ctx := context.Background()

	cached, err := s.redis.Get(ctx, cacheKey).Result()
	if err == nil {
		var product Product
		if json.Unmarshal([]byte(cached), &product) == nil {
			return &product, nil
		}
	}

	// Cache'de yoksa veritabanından al
	product, err := s.repo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("product not found: %w", err)
	}

	// Cache'e kaydet (5 dakika)
	if productJSON, err := json.Marshal(product); err == nil {
		s.redis.Set(ctx, cacheKey, productJSON, 5*time.Minute)
	}

	return product, nil
}

func (s *Service) UpdateProduct(id uint, req UpdateProductRequest) (*Product, error) {
	product, err := s.repo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("product not found: %w", err)
	}

	// Partial update
	if req.Name != nil {
		product.Name = *req.Name
	}
	if req.Description != nil {
		product.Description = *req.Description
	}
	if req.Price != nil {
		product.Price = *req.Price
	}
	if req.Stock != nil {
		product.Stock = *req.Stock
	}
	if req.Category != nil {
		product.Category = *req.Category
	}
	if req.ImageURL != nil {
		product.ImageURL = *req.ImageURL
	}
	if req.IsActive != nil {
		product.IsActive = *req.IsActive
	}

	if err := s.repo.Update(product); err != nil {
		return nil, fmt.Errorf("failed to update product: %w", err)
	}

	// Cache'i temizle
	s.clearProductCache(id)
	s.clearCache()

	return product, nil
}

func (s *Service) DeleteProduct(id uint) error {
	if err := s.repo.Delete(id); err != nil {
		return fmt.Errorf("failed to delete product: %w", err)
	}

	// Cache'i temizle
	s.clearProductCache(id)
	s.clearCache()

	return nil
}

func (s *Service) ListProducts(filter ProductFilter) (*ProductResponse, error) {
	// Cache key oluştur
	cacheKey := fmt.Sprintf("products:filter:%+v", filter)
	ctx := context.Background()

	// Cache'den kontrol et
	cached, err := s.redis.Get(ctx, cacheKey).Result()
	if err == nil {
		var response ProductResponse
		if json.Unmarshal([]byte(cached), &response) == nil {
			return &response, nil
		}
	}

	// Cache'de yoksa veritabanından al
	response, err := s.repo.List(filter)
	if err != nil {
		return nil, fmt.Errorf("failed to list products: %w", err)
	}

	// Cache'e kaydet (2 dakika)
	if responseJSON, err := json.Marshal(response); err == nil {
		s.redis.Set(ctx, cacheKey, responseJSON, 2*time.Minute)
	}

	return response, nil
}

func (s *Service) GetCategories() ([]string, error) {
	cacheKey := "product:categories"
	ctx := context.Background()

	// Cache'den kontrol et
	cached, err := s.redis.Get(ctx, cacheKey).Result()
	if err == nil {
		var categories []string
		if json.Unmarshal([]byte(cached), &categories) == nil {
			return categories, nil
		}
	}

	// Cache'de yoksa veritabanından al
	categories, err := s.repo.GetCategories()
	if err != nil {
		return nil, fmt.Errorf("failed to get categories: %w", err)
	}

	// Cache'e kaydet (10 dakika)
	if categoriesJSON, err := json.Marshal(categories); err == nil {
		s.redis.Set(ctx, cacheKey, categoriesJSON, 10*time.Minute)
	}

	return categories, nil
}

func (s *Service) CheckStock(id uint, quantity int) (bool, error) {
	return s.repo.CheckStock(id, quantity)
}

func (s *Service) UpdateStock(id uint, quantity int) error {
	if err := s.repo.UpdateStock(id, quantity); err != nil {
		return fmt.Errorf("failed to update stock: %w", err)
	}

	// Cache'i temizle
	s.clearProductCache(id)
	return nil
}

func (s *Service) clearCache() {
	ctx := context.Background()
	pattern := "products:*"
	
	keys, err := s.redis.Keys(ctx, pattern).Result()
	if err != nil {
		logrus.Warn("Failed to get cache keys:", err)
		return
	}

	if len(keys) > 0 {
		s.redis.Del(ctx, keys...)
	}

	// Categories cache'i de temizle
	s.redis.Del(ctx, "product:categories")
}

func (s *Service) clearProductCache(id uint) {
	ctx := context.Background()
	cacheKey := fmt.Sprintf("product:%d", id)
	s.redis.Del(ctx, cacheKey)
}
