package basket

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"keycloak-microservices/internal/auth"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) RegisterRoutes(router *gin.Engine, authMiddleware gin.HandlerFunc) {
	v1 := router.Group("/v1")
	{
		basket := v1.Group("/basket")
		basket.Use(authMiddleware) // Tüm basket endpoint'leri authentication gerektirir
		{
			basket.GET("", h.GetBasket)
			basket.POST("/items", h.AddItem)
			basket.PUT("/items/:productId", h.UpdateItem)
			basket.DELETE("/items/:productId", h.RemoveItem)
			basket.DELETE("", h.ClearBasket)
		}
	}
}

func (h *Handler) GetBasket(c *gin.Context) {
	user, err := auth.GetCurrentUser(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not found"})
		return
	}

	basket, err := h.service.GetBasket(user.Sub)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get basket", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": basket})
}

func (h *Handler) AddItem(c *gin.Context) {
	user, err := auth.GetCurrentUser(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not found"})
		return
	}

	var req AddItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request", "details": err.Error()})
		return
	}

	basket, err := h.service.AddItem(user.Sub, req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to add item", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": basket})
}

func (h *Handler) UpdateItem(c *gin.Context) {
	user, err := auth.GetCurrentUser(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not found"})
		return
	}

	productIDStr := c.Param("productId")
	productID, err := strconv.ParseUint(productIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid product ID"})
		return
	}

	var req UpdateItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request", "details": err.Error()})
		return
	}

	basket, err := h.service.UpdateItem(user.Sub, uint(productID), req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to update item", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": basket})
}

func (h *Handler) RemoveItem(c *gin.Context) {
	user, err := auth.GetCurrentUser(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not found"})
		return
	}

	productIDStr := c.Param("productId")
	productID, err := strconv.ParseUint(productIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid product ID"})
		return
	}

	basket, err := h.service.RemoveItem(user.Sub, uint(productID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to remove item", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": basket})
}

func (h *Handler) ClearBasket(c *gin.Context) {
	user, err := auth.GetCurrentUser(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not found"})
		return
	}

	if err := h.service.ClearBasket(user.Sub); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to clear basket", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Basket cleared successfully"})
}
