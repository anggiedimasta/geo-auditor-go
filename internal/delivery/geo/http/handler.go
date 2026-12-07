package http

import (
	"net/http"

	usecase "github.com/anggiedimasta/geo-auditor/internal/usecase/geo"
	"github.com/labstack/echo/v4"
)

type GeoHandler struct {
	auditUsecase usecase.AuditUsecase
}

func NewGeoHandler(auditUsecase usecase.AuditUsecase) *GeoHandler {
	return &GeoHandler{auditUsecase: auditUsecase}
}

func (h *GeoHandler) Audit(c echo.Context) error {
	url := c.QueryParam("url")
	if url == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Missing url parameter"})
	}

	report, err := h.auditUsecase.Audit(url)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, report)
}

func (h *GeoHandler) RegisterRoutes(e *echo.Echo) {
	e.GET("/api/audit", h.Audit)
}
