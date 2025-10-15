package report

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
	r.GET("/reports/species", h.SpeciesReport)
	r.GET("/reports/transactions", h.TransactionReport)
}

func (h *Handler) SpeciesReport(c echo.Context) error {
	report, err := h.service.GenerateSpeciesReport()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to generate species report"})
	}
	return c.JSON(http.StatusOK, report)
}

func (h *Handler) TransactionReport(c echo.Context) error {
	report, err := h.service.GenerateTransactionReport()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to generate transaction report"})
	}
	return c.JSON(http.StatusOK, report)
}
