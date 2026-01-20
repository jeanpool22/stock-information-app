package handlers

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/jcortesg/stock-information-app/backend/internal/services"
)

type RecommendationHandler struct {
	recommendationService services.RecommendationService
}

func NewRecommendationHandler(recommendationService services.RecommendationService) *RecommendationHandler {
	return &RecommendationHandler{
		recommendationService: recommendationService,
	}
}

func (h *RecommendationHandler) GetRecommendations(c *gin.Context) {
	limitStr := c.DefaultQuery("limit", strconv.Itoa(DefaultLimit))
	minScoreStr := c.DefaultQuery("min_score", fmt.Sprintf("%.1f", DefaultMinScore))

	limit, err := strconv.Atoi(limitStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "limit debe ser un número entero válido",
		})
		return
	}

	if limit < MinLimit || limit > MaxLimit {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": fmt.Sprintf("limit debe ser un número entero entre %d y %d", MinLimit, MaxLimit),
		})
		return
	}

	minScore, err := strconv.ParseFloat(minScoreStr, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "min_score debe ser un número decimal válido",
		})
		return
	}

	if minScore < MinScoreValue || minScore > MaxScoreValue {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": fmt.Sprintf("min_score debe estar entre %.1f y %.1f", MinScoreValue, MaxScoreValue),
		})
		return
	}

	recommendations, err := h.recommendationService.GetRecommendations(c.Request.Context(), limit, minScore)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Error generando recomendaciones",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    recommendations,
		"metadata": gin.H{
			"total_returned": len(recommendations),
			"limit":          limit,
			"min_score":      minScore,
		},
	})
}

func (h *RecommendationHandler) GetStockRecommendation(c *gin.Context) {
	ticker := c.Param("ticker")
	if ticker == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "ticker es requerido",
		})
		return
	}

	recommendation, err := h.recommendationService.GetRecommendationForStock(c.Request.Context(), ticker)
	if err != nil {
		if errors.Is(err, services.ErrTickerNotFound) {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "no se encontró información para el ticker " + ticker,
			})
			return
		}
		if errors.Is(err, services.ErrTickerNotEligible) {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "el ticker " + ticker + " no cumple los criterios de elegibilidad",
			})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Error generando recomendación para el ticker",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    recommendation,
	})
}

func (h *RecommendationHandler) GetRecommendationStats(c *gin.Context) {
	stats, err := h.recommendationService.GetRecommendationStats(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Error obteniendo estadísticas",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    stats,
	})
}
