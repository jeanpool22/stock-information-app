package services

import (
	"context"
	"fmt"
	"log"
	"sort"
	"time"

	"github.com/jcortesg/stock-information-app/backend/internal/models"
	"github.com/jcortesg/stock-information-app/backend/internal/repository"
)

type RecommendationService interface {
	GetRecommendations(ctx context.Context, limit int, minScore float64) ([]models.StockRecommendation, error)
	GetRecommendationForStock(ctx context.Context, ticker string) (*models.StockRecommendation, error)
	GetRecommendationStats(ctx context.Context) (*models.RecommendationStats, error)
}

type recommendationService struct {
	stockRepo repository.StockRepository
}

func NewRecommendationService(repo repository.StockRepository) RecommendationService {
	return &recommendationService{
		stockRepo: repo,
	}
}

func (s *recommendationService) GetRecommendations(ctx context.Context, limit int, minScore float64) ([]models.StockRecommendation, error) {
	log.Printf("Iniciando generación de recomendaciones (limit=%d, minScore=%.1f)", limit, minScore)

	limit = s.normalizeLimit(limit)
	minScore = s.normalizeMinScore(minScore)

	allStocks, err := s.stockRepo.FindAll(ctx, MaxStocksForAnalysis, 0)
	if err != nil {
		return nil, fmt.Errorf("error obteniendo stocks: %w", err)
	}

	log.Printf("Total de stocks obtenidos: %d", len(allStocks))

	eligibleStocks := s.filterEligibleStocks(allStocks)
	log.Printf("Stocks elegibles después de filtrado: %d", len(eligibleStocks))

	if len(eligibleStocks) == 0 {
		log.Println("Advertencia: no hay stocks elegibles para recomendación")
		return []models.StockRecommendation{}, nil
	}

	recommendations := s.calculateAllRecommendations(eligibleStocks)
	recommendations = s.sortByScore(recommendations)
	recommendations = s.filterByMinScore(recommendations, minScore)

	log.Printf("Recomendaciones después de filtrar por minScore (%.1f): %d", minScore, len(recommendations))

	if len(recommendations) > limit {
		recommendations = recommendations[:limit]
	}

	log.Printf("Recomendaciones finales retornadas: %d", len(recommendations))

	return recommendations, nil
}

func (s *recommendationService) normalizeLimit(limit int) int {
	if limit < MinRecommendationLimit {
		return DefaultRecommendationLimit
	}
	if limit > MaxRecommendationLimit {
		return MaxRecommendationLimit
	}
	return limit
}

func (s *recommendationService) normalizeMinScore(minScore float64) float64 {
	if minScore < MinRecommendationScore {
		return MinRecommendationScore
	}
	if minScore > MaxRecommendationScore {
		return MaxRecommendationScore
	}
	return minScore
}

func (s *recommendationService) calculateAllRecommendations(stocks []*models.Stock) []models.StockRecommendation {
	recommendations := make([]models.StockRecommendation, 0, len(stocks))
	for _, stock := range stocks {
		rec := s.calculateRecommendation(stock)
		recommendations = append(recommendations, rec)
	}
	return recommendations
}

func (s *recommendationService) sortByScore(recommendations []models.StockRecommendation) []models.StockRecommendation {
	sort.Slice(recommendations, func(i, j int) bool {
		return recommendations[i].Score > recommendations[j].Score
	})
	return recommendations
}

func (s *recommendationService) filterByMinScore(recommendations []models.StockRecommendation, minScore float64) []models.StockRecommendation {
	filtered := make([]models.StockRecommendation, 0)
	for _, rec := range recommendations {
		if rec.Score >= minScore {
			filtered = append(filtered, rec)
		}
	}
	return filtered
}

func (s *recommendationService) GetRecommendationForStock(ctx context.Context, ticker string) (*models.StockRecommendation, error) {
	log.Printf("Generando recomendación para ticker: %s", ticker)

	stocks, err := s.stockRepo.FindByTicker(ctx, ticker)
	if err != nil {
		return nil, fmt.Errorf("error obteniendo stocks del ticker: %w", err)
	}

	if len(stocks) == 0 {
		return nil, ErrTickerNotFound
	}

	latestStock := stocks[0]

	if !s.isStockEligible(latestStock) {
		return nil, ErrTickerNotEligible
	}

	rec := s.calculateRecommendation(latestStock)

	return &rec, nil
}

func (s *recommendationService) GetRecommendationStats(ctx context.Context) (*models.RecommendationStats, error) {
	log.Println("Generando estadísticas de recomendación")

	totalCount, err := s.stockRepo.Count(ctx)
	if err != nil {
		return nil, fmt.Errorf("error obteniendo total count: %w", err)
	}

	allStocks, err := s.stockRepo.FindAll(ctx, MaxStocksForAnalysis, 0)
	if err != nil {
		return nil, fmt.Errorf("error obteniendo stocks: %w", err)
	}

	eligibleStocks := s.filterEligibleStocks(allStocks)

	avgScore := s.calculateAverageScore(eligibleStocks)

	stats := &models.RecommendationStats{
		TotalAnalyzed: totalCount,
		TotalEligible: len(eligibleStocks),
		AverageScore:  avgScore,
		GeneratedAt:   time.Now().Format(time.RFC3339),
	}

	log.Printf("Estadísticas: %d analizados, %d elegibles, score promedio: %.2f",
		stats.TotalAnalyzed, stats.TotalEligible, stats.AverageScore)

	return stats, nil
}

func (s *recommendationService) calculateAverageScore(stocks []*models.Stock) float64 {
	if len(stocks) == 0 {
		return 0
	}

	var totalScore float64
	for _, stock := range stocks {
		rec := s.calculateRecommendation(stock)
		totalScore += rec.Score
	}

	return totalScore / float64(len(stocks))
}

func (s *recommendationService) filterEligibleStocks(stocks []*models.Stock) []*models.Stock {
	eligible := make([]*models.Stock, 0)

	for _, stock := range stocks {
		if s.isStockEligible(stock) {
			eligible = append(eligible, stock)
		}
	}

	return eligible
}

func (s *recommendationService) isStockEligible(stock *models.Stock) bool {
	if stock.TargetFrom == nil || stock.TargetTo == nil {
		return false
	}

	if *stock.TargetTo <= *stock.TargetFrom {
		return false
	}

	if stock.RatingCurrent != nil {
		rating := *stock.RatingCurrent
		normalizedRating := NormalizeRating(rating)
		if normalizedRating >= RatingSellThreshold {
			return false
		}
	}

	if stock.PublishedAt != nil {
		now := time.Now()
		days := int(now.Sub(*stock.PublishedAt).Hours() / 24)
		if days > MaxDaysOldForEligibility {
			return false
		}
	} else {
		return false
	}

	return true
}

func (s *recommendationService) calculateRecommendation(stock *models.Stock) models.StockRecommendation {
	potencial := s.calculatePotencial(stock)
	scorePotencial := ScorePotencial(potencial)

	priorRating, currentRating := s.extractRatings(stock)
	scoreRating := ScoreRating(priorRating, currentRating)

	action := s.extractAction(stock)
	scoreAccion := ScoreAccion(action)

	scoreFrescura, daysOld := s.calculateFrescura(stock)

	scoreTotal := s.calculateTotalScore(scorePotencial, scoreRating, scoreAccion, scoreFrescura)

	recommendation := ClassifyRecommendation(scoreTotal)
	ratingChange := GetRatingChange(priorRating, currentRating)

	rec := models.StockRecommendation{
		Stock:          stock,
		Score:          scoreTotal,
		Potencial:      potencial,
		RatingChange:   ratingChange,
		DaysOld:        daysOld,
		Recommendation: recommendation,
		Metrics: models.RecommendationMetrics{
			ScorePotencial: scorePotencial,
			ScoreRating:    scoreRating,
			ScoreAccion:    scoreAccion,
			ScoreFrescura:  scoreFrescura,
		},
	}

	rec.Reason = GenerateReason(rec)

	return rec
}

func (s *recommendationService) calculatePotencial(stock *models.Stock) float64 {
	if stock.TargetFrom != nil && stock.TargetTo != nil {
		return CalculatePotencial(*stock.TargetFrom, *stock.TargetTo)
	}
	return 0.0
}

func (s *recommendationService) extractRatings(stock *models.Stock) (string, string) {
	var priorRating, currentRating string
	if stock.RatingPrior != nil {
		priorRating = *stock.RatingPrior
	}
	if stock.RatingCurrent != nil {
		currentRating = *stock.RatingCurrent
	}
	return priorRating, currentRating
}

func (s *recommendationService) extractAction(stock *models.Stock) string {
	if stock.Action != nil {
		return *stock.Action
	}
	return ""
}

func (s *recommendationService) calculateFrescura(stock *models.Stock) (int, int) {
	if stock.PublishedAt != nil {
		scoreFrescura := ScoreFrescura(*stock.PublishedAt)
		daysOld := int(time.Now().Sub(*stock.PublishedAt).Hours() / 24)
		return scoreFrescura, daysOld
	}
	return 0, 0
}

func (s *recommendationService) calculateTotalScore(potencial, rating, accion, frescura int) float64 {
	return float64(potencial)*WeightPotencial +
		float64(rating)*WeightRating +
		float64(accion)*WeightAccion +
		float64(frescura)*WeightFrescura
}
