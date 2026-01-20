package services

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/jcortesg/stock-information-app/backend/internal/models"
	"github.com/jcortesg/stock-information-app/backend/internal/repository"
	"github.com/stretchr/testify/assert"
)

func createTestStock(ticker string, targetFrom, targetTo float64, rating string, daysAgo int) *models.Stock {
	publishedAt := time.Now().AddDate(0, 0, -daysAgo)
	ratingCurrent := rating

	stock := &models.Stock{
		Ticker:        ticker,
		CompanyName:   fmt.Sprintf("%s Inc.", ticker),
		TargetFrom:    &targetFrom,
		TargetTo:      &targetTo,
		RatingCurrent: &ratingCurrent,
		PublishedAt:   &publishedAt,
	}

	return stock
}

func TestRecommendationService_GetRecommendations(t *testing.T) {
	tests := []struct {
		name           string
		limit          int
		minScore       float64
		mockStocks     []*models.Stock
		expectedCount  int
		validateResult func(t *testing.T, recs []models.StockRecommendation)
	}{
		{
			name:     "returns top recommendations sorted by score",
			limit:    3,
			minScore: 0.0,
			mockStocks: []*models.Stock{
				createTestStock("AAPL", 100.0, 130.0, "Buy", 5),
				createTestStock("GOOGL", 100.0, 110.0, "Buy", 3),
				createTestStock("MSFT", 100.0, 105.0, "Hold", 10),
				createTestStock("TSLA", 100.0, 125.0, "Buy", 7),
			},
			expectedCount: 3,
			validateResult: func(t *testing.T, recs []models.StockRecommendation) {
				assert.Equal(t, 3, len(recs), "should return exactly 3 recommendations")
				assert.True(t, recs[0].Score >= recs[1].Score, "first recommendation should have highest score")
				assert.True(t, recs[1].Score >= recs[2].Score, "recommendations should be sorted by score")
			},
		},
		{
			name:     "filters by minimum score",
			limit:    10,
			minScore: 7.0,
			mockStocks: []*models.Stock{
				createTestStock("AAPL", 100.0, 130.0, "Buy", 5),
				createTestStock("MSFT", 100.0, 105.0, "Hold", 10),
			},
			expectedCount: 1,
			validateResult: func(t *testing.T, recs []models.StockRecommendation) {
				for _, rec := range recs {
					assert.GreaterOrEqual(t, rec.Score, 7.0, "all recommendations should meet minimum score")
				}
			},
		},
		{
			name:     "filters out ineligible stocks",
			limit:    10,
			minScore: 0.0,
			mockStocks: []*models.Stock{
				createTestStock("AAPL", 100.0, 130.0, "Buy", 5),
				createTestStock("OLD", 100.0, 110.0, "Buy", 100),
				createTestStock("SELL", 100.0, 110.0, "Sell", 5),
				createTestStock("DOWN", 120.0, 100.0, "Buy", 5),
			},
			expectedCount: 1,
			validateResult: func(t *testing.T, recs []models.StockRecommendation) {
				assert.Equal(t, "AAPL", recs[0].Stock.Ticker, "only eligible stock should be returned")
			},
		},
		{
			name:           "handles empty stock list",
			limit:          10,
			minScore:       0.0,
			mockStocks:     []*models.Stock{},
			expectedCount:  0,
			validateResult: func(t *testing.T, recs []models.StockRecommendation) {
				assert.Empty(t, recs, "should return empty slice when no stocks")
			},
		},
		{
			name:     "clamps limit to maximum of 50",
			limit:    100,
			minScore: 0.0,
			mockStocks: func() []*models.Stock {
				stocks := make([]*models.Stock, 60)
				for i := 0; i < 60; i++ {
					stocks[i] = createTestStock(fmt.Sprintf("STOCK%d", i), 100.0, 120.0, "Buy", 5)
				}
				return stocks
			}(),
			expectedCount: 50,
			validateResult: func(t *testing.T, recs []models.StockRecommendation) {
				assert.LessOrEqual(t, len(recs), 50, "should not return more than 50 recommendations")
			},
		},
		{
			name:     "validates score calculation",
			limit:    1,
			minScore: 0.0,
			mockStocks: []*models.Stock{
				createTestStock("TEST", 100.0, 120.0, "Buy", 3),
			},
			expectedCount: 1,
			validateResult: func(t *testing.T, recs []models.StockRecommendation) {
				rec := recs[0]
				assert.Equal(t, 20.0, rec.Potencial, "should calculate correct potencial")
				assert.Greater(t, rec.Score, 0.0, "score should be positive")
				assert.LessOrEqual(t, rec.Score, 10.0, "score should not exceed 10")
				assert.NotEmpty(t, rec.Recommendation, "should have recommendation classification")
				assert.NotEmpty(t, rec.Reason, "should have reason text")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := repository.NewMockStockRepository()
			service := NewRecommendationService(mockRepo)

			mockRepo.On("FindAll", context.Background(), 10000, 0).Return(tt.mockStocks, nil)

			recs, err := service.GetRecommendations(context.Background(), tt.limit, tt.minScore)

			assert.NoError(t, err, "should not return error")
			assert.Equal(t, tt.expectedCount, len(recs), "should return expected number of recommendations")

			if tt.validateResult != nil {
				tt.validateResult(t, recs)
			}

			mockRepo.AssertExpectations(t)
		})
	}
}

func TestRecommendationService_GetRecommendations_Error(t *testing.T) {
	mockRepo := repository.NewMockStockRepository()
	service := NewRecommendationService(mockRepo)

	expectedErr := fmt.Errorf("database error")
	mockRepo.On("FindAll", context.Background(), 10000, 0).Return(nil, expectedErr)

	recs, err := service.GetRecommendations(context.Background(), 10, 0.0)

	assert.Error(t, err, "should return error when repository fails")
	assert.Nil(t, recs, "should return nil recommendations on error")
	assert.Contains(t, err.Error(), "error obteniendo stocks", "error message should be descriptive")

	mockRepo.AssertExpectations(t)
}

func TestRecommendationService_GetRecommendationForStock(t *testing.T) {
	tests := []struct {
		name           string
		ticker         string
		mockStocks     []*models.Stock
		expectError    bool
		validateResult func(t *testing.T, rec *models.StockRecommendation)
	}{
		{
			name:   "returns recommendation for valid ticker",
			ticker: "AAPL",
			mockStocks: []*models.Stock{
				createTestStock("AAPL", 100.0, 120.0, "Buy", 5),
			},
			expectError: false,
			validateResult: func(t *testing.T, rec *models.StockRecommendation) {
				assert.NotNil(t, rec, "should return recommendation")
				assert.Equal(t, "AAPL", rec.Stock.Ticker, "should match requested ticker")
				assert.Equal(t, 20.0, rec.Potencial, "should calculate correct potencial")
				assert.Greater(t, rec.Score, 0.0, "should have positive score")
			},
		},
		{
			name:   "uses most recent stock when multiple exist",
			ticker: "MSFT",
			mockStocks: []*models.Stock{
				createTestStock("MSFT", 100.0, 120.0, "Buy", 3),
				createTestStock("MSFT", 100.0, 110.0, "Hold", 10),
			},
			expectError: false,
			validateResult: func(t *testing.T, rec *models.StockRecommendation) {
				assert.Equal(t, 20.0, rec.Potencial, "should use most recent stock (first in list)")
				assert.Equal(t, 3, rec.DaysOld, "should use most recent stock")
			},
		},
		{
			name:        "returns error when ticker not found",
			ticker:      "NOTFOUND",
			mockStocks:  []*models.Stock{},
			expectError: true,
			validateResult: func(t *testing.T, rec *models.StockRecommendation) {
				assert.Nil(t, rec, "should return nil on error")
			},
		},
		{
			name:   "returns error when stock is not eligible",
			ticker: "OLD",
			mockStocks: []*models.Stock{
				createTestStock("OLD", 100.0, 110.0, "Buy", 100),
			},
			expectError: true,
			validateResult: func(t *testing.T, rec *models.StockRecommendation) {
				assert.Nil(t, rec, "should return nil when stock not eligible")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := repository.NewMockStockRepository()
			service := NewRecommendationService(mockRepo)

			mockRepo.On("FindByTicker", context.Background(), tt.ticker).Return(tt.mockStocks, nil)

			rec, err := service.GetRecommendationForStock(context.Background(), tt.ticker)

			if tt.expectError {
				assert.Error(t, err, "should return error")
			} else {
				assert.NoError(t, err, "should not return error")
			}

			if tt.validateResult != nil {
				tt.validateResult(t, rec)
			}

			mockRepo.AssertExpectations(t)
		})
	}
}

func TestRecommendationService_GetRecommendationForStock_RepositoryError(t *testing.T) {
	mockRepo := repository.NewMockStockRepository()
	service := NewRecommendationService(mockRepo)

	expectedErr := fmt.Errorf("database error")
	mockRepo.On("FindByTicker", context.Background(), "AAPL").Return(nil, expectedErr)

	rec, err := service.GetRecommendationForStock(context.Background(), "AAPL")

	assert.Error(t, err, "should return error when repository fails")
	assert.Nil(t, rec, "should return nil recommendation on error")
	assert.Contains(t, err.Error(), "error obteniendo stocks del ticker", "error message should be descriptive")

	mockRepo.AssertExpectations(t)
}

func TestRecommendationService_GetRecommendationStats(t *testing.T) {
	tests := []struct {
		name           string
		totalCount     int
		mockStocks     []*models.Stock
		validateResult func(t *testing.T, stats *models.RecommendationStats)
	}{
		{
			name:       "calculates correct statistics",
			totalCount: 5,
			mockStocks: []*models.Stock{
				createTestStock("AAPL", 100.0, 120.0, "Buy", 5),
				createTestStock("GOOGL", 100.0, 110.0, "Buy", 3),
				createTestStock("MSFT", 100.0, 105.0, "Buy", 7),
				createTestStock("OLD", 100.0, 110.0, "Buy", 100),
				createTestStock("SELL", 100.0, 110.0, "Sell", 5),
			},
			validateResult: func(t *testing.T, stats *models.RecommendationStats) {
				assert.Equal(t, 5, stats.TotalAnalyzed, "should count all stocks")
				assert.Equal(t, 3, stats.TotalEligible, "should count only eligible stocks")
				assert.Greater(t, stats.AverageScore, 0.0, "average score should be positive")
				assert.LessOrEqual(t, stats.AverageScore, 10.0, "average score should not exceed 10")
				assert.NotEmpty(t, stats.GeneratedAt, "should have generation timestamp")
			},
		},
		{
			name:       "handles zero eligible stocks",
			totalCount: 2,
			mockStocks: []*models.Stock{
				createTestStock("OLD", 100.0, 110.0, "Buy", 100),
				createTestStock("SELL", 100.0, 110.0, "Sell", 5),
			},
			validateResult: func(t *testing.T, stats *models.RecommendationStats) {
				assert.Equal(t, 2, stats.TotalAnalyzed, "should count all stocks")
				assert.Equal(t, 0, stats.TotalEligible, "should have zero eligible stocks")
				assert.Equal(t, 0.0, stats.AverageScore, "average score should be zero when no eligible stocks")
			},
		},
		{
			name:       "handles empty stock list",
			totalCount: 0,
			mockStocks: []*models.Stock{},
			validateResult: func(t *testing.T, stats *models.RecommendationStats) {
				assert.Equal(t, 0, stats.TotalAnalyzed, "should have zero analyzed stocks")
				assert.Equal(t, 0, stats.TotalEligible, "should have zero eligible stocks")
				assert.Equal(t, 0.0, stats.AverageScore, "average score should be zero")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := repository.NewMockStockRepository()
			service := NewRecommendationService(mockRepo)

			mockRepo.On("Count", context.Background()).Return(tt.totalCount, nil)
			mockRepo.On("FindAll", context.Background(), 10000, 0).Return(tt.mockStocks, nil)

			stats, err := service.GetRecommendationStats(context.Background())

			assert.NoError(t, err, "should not return error")
			assert.NotNil(t, stats, "should return stats")

			if tt.validateResult != nil {
				tt.validateResult(t, stats)
			}

			mockRepo.AssertExpectations(t)
		})
	}
}

func TestRecommendationService_GetRecommendationStats_Errors(t *testing.T) {
	tests := []struct {
		name          string
		setupMock     func(mockRepo *repository.MockStockRepository)
		expectedError string
	}{
		{
			name: "returns error when Count fails",
			setupMock: func(mockRepo *repository.MockStockRepository) {
				mockRepo.On("Count", context.Background()).Return(0, fmt.Errorf("count error"))
			},
			expectedError: "error obteniendo total count",
		},
		{
			name: "returns error when FindAll fails",
			setupMock: func(mockRepo *repository.MockStockRepository) {
				mockRepo.On("Count", context.Background()).Return(10, nil)
				mockRepo.On("FindAll", context.Background(), 10000, 0).Return(nil, fmt.Errorf("findall error"))
			},
			expectedError: "error obteniendo stocks",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := repository.NewMockStockRepository()
			service := NewRecommendationService(mockRepo)

			tt.setupMock(mockRepo)

			stats, err := service.GetRecommendationStats(context.Background())

			assert.Error(t, err, "should return error")
			assert.Nil(t, stats, "should return nil stats on error")
			assert.Contains(t, err.Error(), tt.expectedError, "error message should be descriptive")

			mockRepo.AssertExpectations(t)
		})
	}
}
