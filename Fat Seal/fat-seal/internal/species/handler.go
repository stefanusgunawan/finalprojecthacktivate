package species

import (
	"fat-seal/pkg/middleware"
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"
)

type Handler struct {
	service Service
}

func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) RegisterRoutes(r middleware.Router) {
	r.POST("/species", h.Create)
	r.GET("/species", h.GetAll)
	r.GET("/species/:id", h.GetByID)
	r.PUT("/species/:id", h.Update)
	r.DELETE("/species/:id", h.Delete)
}

func (h *Handler) Create(c echo.Context) error {
	var sp Species
	if err := c.Bind(&sp); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}
	if err := h.service.AddSpecies(sp); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to create species"})
	}
	return c.JSON(http.StatusCreated, sp)
}

func (h *Handler) GetAll(c echo.Context) error {
	species, err := h.service.ListSpecies()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to fetch species"})
	}
	return c.JSON(http.StatusOK, species)
}

func (h *Handler) GetByID(c echo.Context) error {
	id, _ := strconv.Atoi(c.Param("id"))
	species, err := h.service.GetSpecies(id)
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "species not found"})
	}
	return c.JSON(http.StatusOK, species)
}

func (h *Handler) Update(c echo.Context) error {
	id, _ := strconv.Atoi(c.Param("id"))
	var sp Species
	if err := c.Bind(&sp); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}
	sp.ID = id
	if err := h.service.UpdateSpecies(sp); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to update species"})
	}
	return c.JSON(http.StatusOK, sp)
}

func (h *Handler) Delete(c echo.Context) error {
	id, _ := strconv.Atoi(c.Param("id"))
	if err := h.service.DeleteSpecies(id); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to delete species"})
	}
	return c.JSON(http.StatusOK, map[string]string{"message": "species deleted"})
}
