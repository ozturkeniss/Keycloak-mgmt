package payment

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"keycloak-microservices/internal/auth"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) RegisterRoutes(router *gin.Engine, authMiddleware gin.HandlerFunc, adminMiddleware gin.HandlerFunc) {
	v1 := router.Group("/v1")
	{
		payments := v1.Group("/payments")
		{
			// Protected endpoints (requires authentication)
			protected := payments.Group("")
			protected.Use(authMiddleware)
			{
				protected.POST("", h.CreatePayment)
				protected.POST("/from-basket", h.CreatePaymentFromBasket)
				protected.POST("/:orderId/process", h.ProcessPayment)
				protected.GET("/my", h.GetMyPayments)
				protected.GET("/:id", h.GetPayment)
				protected.GET("/order/:orderId", h.GetPaymentByOrderID)

				// Admin only endpoints
				admin := protected.Group("")
				admin.Use(adminMiddleware)
				{
					admin.GET("/all", h.ListAllPayments)
				}
			}
		}
	}
}

func (h *Handler) CreatePayment(c *gin.Context) {
	user, err := auth.GetCurrentUser(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not found"})
		return
	}

	var req CreatePaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request", "details": err.Error()})
		return
	}

	payment, err := h.service.CreatePayment(user.Sub, req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to create payment", "details": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"data": payment})
}

func (h *Handler) CreatePaymentFromBasket(c *gin.Context) {
	user, err := auth.GetCurrentUser(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not found"})
		return
	}

	var req struct {
		Method PaymentMethod `json:"method" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request", "details": err.Error()})
		return
	}

	// Authorization header'ını al
	authHeader := c.GetHeader("Authorization")
	authToken := strings.TrimPrefix(authHeader, "Bearer ")

	payment, err := h.service.CreatePaymentFromBasket(user.Sub, req.Method, authToken)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to create payment from basket", "details": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"data": payment})
}

func (h *Handler) ProcessPayment(c *gin.Context) {
	orderID := c.Param("orderId")

	var req ProcessPaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request", "details": err.Error()})
		return
	}

	payment, err := h.service.ProcessPayment(orderID, req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to process payment", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": payment})
}

func (h *Handler) GetPayment(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid payment ID"})
		return
	}

	payment, err := h.service.GetPayment(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Payment not found"})
		return
	}

	// Kullanıcının kendi payment'ına erişip erişemeyeceğini kontrol et
	user, err := auth.GetCurrentUser(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not found"})
		return
	}

	// Admin değilse sadece kendi payment'larını görebilir
	isAdmin := false
	for _, role := range user.Roles {
		if role == "admin" {
			isAdmin = true
			break
		}
	}

	if !isAdmin && payment.OrderID != user.Sub {
		c.JSON(http.StatusForbidden, gin.H{"error": "Access denied"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": payment})
}

func (h *Handler) GetPaymentByOrderID(c *gin.Context) {
	orderID := c.Param("orderId")

	payment, err := h.service.GetPaymentByOrderID(orderID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Payment not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": payment})
}

func (h *Handler) GetMyPayments(c *gin.Context) {
	user, err := auth.GetCurrentUser(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not found"})
		return
	}

	// Pagination parametreleri
	page := 1
	pageSize := 10

	if pageStr := c.Query("page"); pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
			page = p
		}
	}

	if pageSizeStr := c.Query("page_size"); pageSizeStr != "" {
		if ps, err := strconv.Atoi(pageSizeStr); err == nil && ps > 0 && ps <= 100 {
			pageSize = ps
		}
	}

	payments, err := h.service.GetUserPayments(user.Sub, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get payments", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": payments})
}

func (h *Handler) ListAllPayments(c *gin.Context) {
	var filter PaymentFilter

	// Query parametrelerini parse et
	if status := c.Query("status"); status != "" {
		filter.Status = PaymentStatus(status)
	}

	if method := c.Query("method"); method != "" {
		filter.Method = PaymentMethod(method)
	}

	if userID := c.Query("user_id"); userID != "" {
		filter.UserID = userID
	}

	if pageStr := c.Query("page"); pageStr != "" {
		if page, err := strconv.Atoi(pageStr); err == nil && page > 0 {
			filter.Page = page
		}
	}

	if pageSizeStr := c.Query("page_size"); pageSizeStr != "" {
		if pageSize, err := strconv.Atoi(pageSizeStr); err == nil && pageSize > 0 {
			filter.PageSize = pageSize
		}
	}

	payments, err := h.service.ListPayments(filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to list payments", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": payments})
}
