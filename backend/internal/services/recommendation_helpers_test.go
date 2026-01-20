package services

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestCalculatePotencial_PositiveGrowth(t *testing.T) {
	result := CalculatePotencial(100, 150)
	assert.Equal(t, 50.0, result, "Debería calcular 50% de crecimiento")
}

func TestCalculatePotencial_NegativeGrowth(t *testing.T) {
	result := CalculatePotencial(100, 80)
	assert.Equal(t, -20.0, result, "Debería calcular -20% de decrecimiento")
}

func TestCalculatePotencial_NoChange(t *testing.T) {
	result := CalculatePotencial(100, 100)
	assert.Equal(t, 0.0, result, "Debería calcular 0% cuando no hay cambio")
}

func TestCalculatePotencial_ZeroFrom(t *testing.T) {
	result := CalculatePotencial(0, 100)
	assert.Equal(t, 0.0, result, "Debería retornar 0 cuando el precio inicial es 0")
}

func TestCalculatePotencial_LargeGrowth(t *testing.T) {
	result := CalculatePotencial(50, 200)
	assert.Equal(t, 300.0, result, "Debería calcular 300% de crecimiento")
}

func TestScorePotencial_AllRanges(t *testing.T) {
	testCases := []struct {
		name      string
		potencial float64
		expected  int
	}{
		{"Crecimiento >= 20%", 25.0, 10},
		{"Crecimiento exactamente 20%", 20.0, 10},
		{"Crecimiento 30%", 30.0, 10},
		{"Crecimiento 15-19.99%", 17.5, 8},
		{"Crecimiento exactamente 15%", 15.0, 8},
		{"Crecimiento 19.99%", 19.99, 8},
		{"Crecimiento 10-14.99%", 12.0, 6},
		{"Crecimiento exactamente 10%", 10.0, 6},
		{"Crecimiento 14.5%", 14.5, 6},
		{"Crecimiento 5-9.99%", 7.5, 4},
		{"Crecimiento exactamente 5%", 5.0, 4},
		{"Crecimiento 9.99%", 9.99, 4},
		{"Crecimiento 0-4.99%", 2.5, 2},
		{"Crecimiento exactamente 0%", 0.0, 2},
		{"Crecimiento 4.99%", 4.99, 2},
		{"Crecimiento negativo", -5.0, 0},
		{"Crecimiento -10%", -10.0, 0},
		{"Crecimiento -0.01%", -0.01, 0},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := ScorePotencial(tc.potencial)
			assert.Equal(t, tc.expected, result)
		})
	}
}

func TestNormalizeRating_AllCategories(t *testing.T) {
	testCases := []struct {
		rating   string
		expected int
	}{
		{"Outperform", 1},
		{"Strong Buy", 1},
		{"Buy", 1},
		{"BUY", 1},
		{"Upgrade", 2},
		{"upgrade", 2},
		{"Neutral", 3},
		{"Hold", 3},
		{"hold", 3},
		{"Downgrade", 4},
		{"DOWNGRADE", 4},
		{"Underperform", 5},
		{"Sell", 5},
		{"Strong Sell", 5},
		{"SELL", 5},
		{"Unknown Rating", 3},
		{"", 3},
		{"Random Text", 3},
	}

	for _, tc := range testCases {
		t.Run(tc.rating, func(t *testing.T) {
			result := NormalizeRating(tc.rating)
			assert.Equal(t, tc.expected, result, "Rating '%s' debería normalizar a %d", tc.rating, tc.expected)
		})
	}
}

func TestNormalizeRating_WhitespaceHandling(t *testing.T) {
	testCases := []struct {
		rating   string
		expected int
	}{
		{"  Buy  ", 1},
		{"\tOutperform\n", 1},
		{"  Strong Sell  ", 5},
	}

	for _, tc := range testCases {
		t.Run(tc.rating, func(t *testing.T) {
			result := NormalizeRating(tc.rating)
			assert.Equal(t, tc.expected, result)
		})
	}
}

func TestScoreRating_Improvement(t *testing.T) {
	testCases := []struct {
		name          string
		priorRating   string
		currentRating string
		expected      int
	}{
		{"Mejora de Sell a Buy", "Sell", "Buy", 10},
		{"Mejora de Downgrade a Upgrade", "Downgrade", "Upgrade", 10},
		{"Mejora de Neutral a Outperform", "Neutral", "Outperform", 10},
		{"Mejora de Neutral a Upgrade", "Neutral", "Upgrade", 8},
		{"Mejora de Downgrade a Neutral", "Downgrade", "Neutral", 8},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := ScoreRating(tc.priorRating, tc.currentRating)
			assert.Equal(t, tc.expected, result)
		})
	}
}

func TestScoreRating_NoChange(t *testing.T) {
	result := ScoreRating("Buy", "Buy")
	assert.Equal(t, 5, result, "Sin cambio debería dar 5 puntos")

	result2 := ScoreRating("Neutral", "Hold")
	assert.Equal(t, 5, result2, "Ratings equivalentes deberían dar 5 puntos")
}

func TestScoreRating_Degradation(t *testing.T) {
	testCases := []struct {
		name          string
		priorRating   string
		currentRating string
		expected      int
	}{
		{"Empeora de Buy a Upgrade", "Buy", "Upgrade", 2},
		{"Empeora de Neutral a Downgrade", "Neutral", "Downgrade", 2},
		{"Empeora de Buy a Neutral", "Buy", "Neutral", 0},
		{"Empeora de Buy a Sell", "Buy", "Sell", 0},
		{"Empeora de Outperform a Underperform", "Outperform", "Underperform", 0},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := ScoreRating(tc.priorRating, tc.currentRating)
			assert.Equal(t, tc.expected, result)
		})
	}
}

func TestScoreRating_EmptyRatings(t *testing.T) {
	result := ScoreRating("", "Buy")
	assert.Equal(t, 5, result, "Sin rating anterior debería dar 5 puntos")

	result2 := ScoreRating("Buy", "")
	assert.Equal(t, 5, result2, "Sin rating actual debería dar 5 puntos")

	result3 := ScoreRating("", "")
	assert.Equal(t, 5, result3, "Sin ambos ratings debería dar 5 puntos")
}

func TestScoreFrescura_AllRanges(t *testing.T) {
	now := time.Now()

	testCases := []struct {
		name        string
		publishedAt time.Time
		expected    int
	}{
		{"Hoy", now, 10},
		{"Hace 3 días", now.AddDate(0, 0, -3), 10},
		{"Hace 7 días", now.AddDate(0, 0, -7), 10},
		{"Hace 8 días", now.AddDate(0, 0, -8), 8},
		{"Hace 10 días", now.AddDate(0, 0, -10), 8},
		{"Hace 14 días", now.AddDate(0, 0, -14), 8},
		{"Hace 15 días", now.AddDate(0, 0, -15), 6},
		{"Hace 20 días", now.AddDate(0, 0, -20), 6},
		{"Hace 30 días", now.AddDate(0, 0, -30), 6},
		{"Hace 31 días", now.AddDate(0, 0, -31), 4},
		{"Hace 45 días", now.AddDate(0, 0, -45), 4},
		{"Hace 60 días", now.AddDate(0, 0, -60), 4},
		{"Hace 61 días", now.AddDate(0, 0, -61), 2},
		{"Hace 75 días", now.AddDate(0, 0, -75), 2},
		{"Hace 90 días", now.AddDate(0, 0, -90), 2},
		{"Hace 91 días", now.AddDate(0, 0, -91), 0},
		{"Hace 100 días", now.AddDate(0, 0, -100), 0},
		{"Hace 365 días", now.AddDate(0, 0, -365), 0},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := ScoreFrescura(tc.publishedAt)
			assert.Equal(t, tc.expected, result)
		})
	}
}

func TestScoreFrescura_BoundaryValues(t *testing.T) {
	now := time.Now()

	exactly7Days := now.Add(-7 * 24 * time.Hour)
	result := ScoreFrescura(exactly7Days)
	assert.Equal(t, 10, result, "Exactamente 7 días debería ser 10 puntos")

	over7Days := now.Add(-7*24*time.Hour - 1*time.Hour)
	result2 := ScoreFrescura(over7Days)
	assert.Equal(t, 10, result2, "7 días + 1 hora aún es día 7, debería ser 10 puntos")

	exactly8Days := now.Add(-8 * 24 * time.Hour)
	result3 := ScoreFrescura(exactly8Days)
	assert.Equal(t, 8, result3, "Exactamente 8 días debería ser 8 puntos")
}

func TestScoreAccion_AllActions(t *testing.T) {
	testCases := []struct {
		action   string
		expected int
	}{
		{"target raised by", 10},
		{"Raised", 10},
		{"Upgrade", 10},
		{"RAISED", 10},
		{"Outperform", 10},
		{"Reiterated", 7},
		{"Maintains", 7},
		{"reiterated", 7},
		{"Neutral", 5},
		{"Hold", 5},
		{"neutral", 5},
		{"target lowered by", 2},
		{"Lowered", 2},
		{"Downgrade", 2},
		{"LOWERED", 2},
		{"Underperform", 0},
		{"Sell", 0},
		{"SELL", 0},
		{"unknown action", 5},
		{"", 5},
		{"Random text", 5},
	}

	for _, tc := range testCases {
		t.Run(tc.action, func(t *testing.T) {
			result := ScoreAccion(tc.action)
			assert.Equal(t, tc.expected, result, "Acción '%s' debería dar %d puntos", tc.action, tc.expected)
		})
	}
}

func TestScoreAccion_CaseInsensitive(t *testing.T) {
	testCases := []struct {
		action   string
		expected int
	}{
		{"RAISED", 10},
		{"raised", 10},
		{"RaIsEd", 10},
		{"SELL", 0},
		{"sell", 0},
		{"SeLl", 0},
	}

	for _, tc := range testCases {
		t.Run(tc.action, func(t *testing.T) {
			result := ScoreAccion(tc.action)
			assert.Equal(t, tc.expected, result)
		})
	}
}

func TestClassifyRecommendation_AllCategories(t *testing.T) {
	testCases := []struct {
		score    float64
		expected string
	}{
		{10.0, "Strong Buy"},
		{9.5, "Strong Buy"},
		{9.0, "Strong Buy"},
		{8.9, "Buy"},
		{8.0, "Buy"},
		{7.0, "Buy"},
		{6.9, "Hold"},
		{6.0, "Hold"},
		{5.0, "Hold"},
		{4.9, "Consider"},
		{4.0, "Consider"},
		{3.0, "Consider"},
		{2.9, "Avoid"},
		{2.0, "Avoid"},
		{1.0, "Avoid"},
		{0.0, "Avoid"},
	}

	for _, tc := range testCases {
		t.Run(tc.expected, func(t *testing.T) {
			result := ClassifyRecommendation(tc.score)
			assert.Equal(t, tc.expected, result)
		})
	}
}

func TestClassifyRecommendation_BoundaryValues(t *testing.T) {
	assert.Equal(t, "Buy", ClassifyRecommendation(8.99999))
	assert.Equal(t, "Hold", ClassifyRecommendation(6.99999))
	assert.Equal(t, "Consider", ClassifyRecommendation(4.99999))
	assert.Equal(t, "Avoid", ClassifyRecommendation(2.99999))

	assert.Equal(t, "Strong Buy", ClassifyRecommendation(9.0))
	assert.Equal(t, "Buy", ClassifyRecommendation(7.0))
	assert.Equal(t, "Hold", ClassifyRecommendation(5.0))
	assert.Equal(t, "Consider", ClassifyRecommendation(3.0))
	assert.Equal(t, "Avoid", ClassifyRecommendation(0.0))
}

func TestGetRatingChange_Upgraded(t *testing.T) {
	testCases := []struct {
		name          string
		priorRating   string
		currentRating string
	}{
		{"De Neutral a Buy", "Neutral", "Buy"},
		{"De Sell a Neutral", "Sell", "Neutral"},
		{"De Downgrade a Upgrade", "Downgrade", "Upgrade"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := GetRatingChange(tc.priorRating, tc.currentRating)
			assert.Equal(t, "upgraded", result)
		})
	}
}

func TestGetRatingChange_Downgraded(t *testing.T) {
	testCases := []struct {
		name          string
		priorRating   string
		currentRating string
	}{
		{"De Buy a Neutral", "Buy", "Neutral"},
		{"De Upgrade a Downgrade", "Upgrade", "Downgrade"},
		{"De Outperform a Sell", "Outperform", "Sell"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := GetRatingChange(tc.priorRating, tc.currentRating)
			assert.Equal(t, "downgraded", result)
		})
	}
}

func TestGetRatingChange_Maintained(t *testing.T) {
	testCases := []struct {
		name          string
		priorRating   string
		currentRating string
	}{
		{"Buy a Buy", "Buy", "Buy"},
		{"Neutral a Hold", "Neutral", "Hold"},
		{"Sell a Strong Sell", "Sell", "Strong Sell"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := GetRatingChange(tc.priorRating, tc.currentRating)
			assert.Equal(t, "maintained", result)
		})
	}
}

func TestGetRatingChange_NoChange(t *testing.T) {
	testCases := []struct {
		name          string
		priorRating   string
		currentRating string
	}{
		{"Sin rating previo", "", "Buy"},
		{"Sin rating actual", "Buy", ""},
		{"Sin ambos ratings", "", ""},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := GetRatingChange(tc.priorRating, tc.currentRating)
			assert.Equal(t, "no_change", result)
		})
	}
}
