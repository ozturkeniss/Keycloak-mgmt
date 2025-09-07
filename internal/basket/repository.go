package basket

import (
	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) GetByUserID(userID string) (*Basket, error) {
	var basket Basket
	err := r.db.Preload("Items").Where("user_id = ?", userID).First(&basket).Error
	if err == gorm.ErrRecordNotFound {
		// Sepet yoksa yeni bir tane oluştur
		basket = Basket{
			UserID: userID,
			Total:  0,
		}
		if err := r.db.Create(&basket).Error; err != nil {
			return nil, err
		}
		return &basket, nil
	}
	return &basket, err
}

func (r *Repository) UpdateBasket(basket *Basket) error {
	return r.db.Save(basket).Error
}

func (r *Repository) AddItem(basketID uint, item *BasketItem) error {
	// Önce aynı üründen var mı kontrol et
	var existingItem BasketItem
	err := r.db.Where("basket_id = ? AND product_id = ?", basketID, item.ProductID).First(&existingItem).Error
	
	if err == gorm.ErrRecordNotFound {
		// Yeni item ekle
		item.BasketID = basketID
		return r.db.Create(item).Error
	} else if err != nil {
		return err
	} else {
		// Mevcut item'ı güncelle
		existingItem.Quantity += item.Quantity
		existingItem.Subtotal = float64(existingItem.Quantity) * existingItem.Price
		return r.db.Save(&existingItem).Error
	}
}

func (r *Repository) UpdateItem(basketID uint, productID uint, quantity int) error {
	var item BasketItem
	err := r.db.Where("basket_id = ? AND product_id = ?", basketID, productID).First(&item).Error
	if err != nil {
		return err
	}

	item.Quantity = quantity
	item.Subtotal = float64(quantity) * item.Price
	return r.db.Save(&item).Error
}

func (r *Repository) RemoveItem(basketID uint, productID uint) error {
	return r.db.Where("basket_id = ? AND product_id = ?", basketID, productID).Delete(&BasketItem{}).Error
}

func (r *Repository) ClearBasket(basketID uint) error {
	// Tüm item'ları sil
	if err := r.db.Where("basket_id = ?", basketID).Delete(&BasketItem{}).Error; err != nil {
		return err
	}

	// Basket total'ı sıfırla
	return r.db.Model(&Basket{}).Where("id = ?", basketID).Update("total", 0).Error
}

func (r *Repository) CalculateTotal(basketID uint) (float64, error) {
	var total float64
	err := r.db.Model(&BasketItem{}).Where("basket_id = ?", basketID).Select("COALESCE(SUM(subtotal), 0)").Scan(&total).Error
	return total, err
}

func (r *Repository) GetBasketWithItems(basketID uint) (*Basket, error) {
	var basket Basket
	err := r.db.Preload("Items").First(&basket, basketID).Error
	return &basket, err
}
