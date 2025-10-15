package transaction

import (
	"fat-seal/pkg/middleware"
	"net/http"

	"github.com/labstack/echo/v4"
)

type Handler struct {
	service Service
}

func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) RegisterRoutes(r middleware.Router) {
	r.POST("/transactions", h.Create)
	r.GET("/transactions", h.GetByUser) // ✅ user_id from JWT, not URL
}
func (h *Handler) Create(c echo.Context) error {
	var tx Transaction
	if err := c.Bind(&tx); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}

	userData, ok := c.Get("user").(map[string]interface{})
	if !ok {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "invalid or missing token"})
	}

	// ✅ Safely convert regardless of int or float64
	var userID int
	switch v := userData["user_id"].(type) {
	case int:
		userID = v
	case int64:
		userID = int(v)
	case float64:
		userID = int(v)
	default:
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "invalid user_id type"})
	}

	tx.UserID = userID

	if err := h.service.AddTransaction(tx); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to create transaction"})
	}
	return c.JSON(http.StatusCreated, tx)
}

func (h *Handler) GetByUser(c echo.Context) error {
	userData, ok := c.Get("user").(map[string]interface{})
	if !ok {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "invalid or missing token"})
	}

	// ✅ Safe conversion again
	var userID int
	switch v := userData["user_id"].(type) {
	case int:
		userID = v
	case int64:
		userID = int(v)
	case float64:
		userID = int(v)
	default:
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "invalid user_id type"})
	}

	txs, err := h.service.GetUserTransactions(userID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to fetch transactions"})
	}
	return c.JSON(http.StatusOK, txs)
}
