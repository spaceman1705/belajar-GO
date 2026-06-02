package article

import (
	"net/http"
	"strconv"

	"github.com/labstack/echo/v5"
)

type ArticleHandler struct {
	svc ArticleService
}

func NewArticleHandler(svc ArticleService) *ArticleHandler {
	return &ArticleHandler{svc: svc}
}

func (h *ArticleHandler) GetAll(c *echo.Context) error {
	var param ArticlePaginationParams

	// bind query params ke struct
	if err := c.Bind(&param); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]any{"error": err.Error()})
	}

	// jika client mengirimkan salah satu param pagination, jalankan fiturnya
	if param.Page > 0 || param.Limit > 0 || param.Search != "" {
		res, err := h.svc.GetWithFields(param)
		if err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]any{"error": err.Error()})
		}

		return c.JSON(http.StatusOK, res)
	}

	// fallback: jika tidak mengirimkan param
	res, err := h.svc.GetAll()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]any{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, res)
}

func (h *ArticleHandler) GetByID(c *echo.Context) error {
	id, _ := strconv.Atoi(c.Param("id"))
	res, err := h.svc.GetByID(uint(id))
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]any{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, res)
}
