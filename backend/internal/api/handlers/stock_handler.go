package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jcortesg/stock-information-app/backend/internal/services"
)

type StockHandler struct {
	stockService services.StockService
}

func NewStockHandler(stockService services.StockService) *StockHandler {
	return &StockHandler{
		stockService: stockService,
	}
}

func (h *StockHandler) SyncStocks(c *gin.Context) {
	count, err := h.stockService.SyncStocksFromAPI(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Error sincronizando stocks",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Sincronización completada exitosamente",
		"count":   count,
	})
}

func (h *StockHandler) GetStocks(c *gin.Context) {
	pageStr := c.DefaultQuery("page", strconv.Itoa(DefaultPage))
	pageSizeStr := c.DefaultQuery("pageSize", strconv.Itoa(DefaultPageSize))
	search := c.DefaultQuery("search", "")
	sortBy := c.DefaultQuery("sort_by", "published_at")
	sortOrder := c.DefaultQuery("sort_order", "desc")

	page, err := strconv.Atoi(pageStr)
	if err != nil || page < DefaultPage {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "page debe ser un número entero mayor a 0",
		})
		return
	}

	pageSize, err := strconv.Atoi(pageSizeStr)
	if err != nil || pageSize < MinPageSize {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "pageSize debe ser un número entero mayor a 0",
		})
		return
	}

	if pageSize > MaxPageSize {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "pageSize no puede ser mayor a 100",
		})
		return
	}

	queryParams := services.StockQueryParams{
		Page:      page,
		PageSize:  pageSize,
		Search:    search,
		SortBy:    sortBy,
		SortOrder: sortOrder,
	}

	stocks, totalCount, err := h.stockService.GetStocksWithFilters(c.Request.Context(), queryParams)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Error obteniendo stocks",
			"details": err.Error(),
		})
		return
	}

	totalPages := (totalCount + pageSize - 1) / pageSize

	c.JSON(http.StatusOK, gin.H{
		"data": stocks,
		"pagination": gin.H{
			"page":        page,
			"pageSize":    pageSize,
			"totalCount":  totalCount,
			"totalPages":  totalPages,
			"hasNextPage": page < totalPages,
			"hasPrevPage": page > 1,
		},
	})
}

func (h *StockHandler) GetStockByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "ID inválido, debe ser un UUID válido",
		})
		return
	}

	stock, err := h.stockService.GetStockByID(c.Request.Context(), id)
	if err != nil {
		if err.Error() == "stock not found" {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "Stock no encontrado",
			})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Error obteniendo stock",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, stock)
}

func (h *StockHandler) GetStocksByTicker(c *gin.Context) {
	ticker := c.Param("ticker")
	if ticker == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "ticker es requerido",
		})
		return
	}

	stocks, err := h.stockService.GetStocksByTicker(c.Request.Context(), ticker)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Error obteniendo stocks por ticker",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"ticker": ticker,
		"count":  len(stocks),
		"data":   stocks,
	})
}
