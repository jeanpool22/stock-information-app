package services

import (
	"fmt"
	"strings"
	"time"

	"github.com/jcortesg/stock-information-app/backend/internal/models"
)

func CalculatePotencial(targetFrom, targetTo float64) float64 {
	if targetFrom == 0 {
		return 0.0
	}
	return ((targetTo - targetFrom) / targetFrom) * 100.0
}

func ScorePotencial(potencial float64) int {
	switch {
	case potencial >= PotencialExcellent:
		return ScoreExcellent
	case potencial >= PotencialHigh:
		return ScoreHigh
	case potencial >= PotencialMedium:
		return ScoreMedium
	case potencial >= PotencialLow:
		return ScoreLow
	case potencial >= PotencialMinimal:
		return ScoreMinimal
	default:
		return ScoreNone
	}
}

func NormalizeRating(rating string) int {
	r := strings.ToLower(strings.TrimSpace(rating))

	if strings.Contains(r, "outperform") ||
		strings.Contains(r, "strong buy") ||
		strings.Contains(r, "buy") {
		return RatingOutperform
	}

	if strings.Contains(r, "upgrade") {
		return RatingUpgrade
	}

	if strings.Contains(r, "neutral") ||
		strings.Contains(r, "hold") {
		return RatingNeutral
	}

	if strings.Contains(r, "downgrade") {
		return RatingDowngrade
	}

	if strings.Contains(r, "underperform") ||
		strings.Contains(r, "sell") ||
		strings.Contains(r, "strong sell") {
		return RatingSell
	}

	return RatingNeutral
}

func ScoreRating(priorRating, currentRating string) int {
	if priorRating == "" || currentRating == "" {
		return ScoreMedium - 1
	}

	prior := NormalizeRating(priorRating)
	current := NormalizeRating(currentRating)

	change := prior - current

	switch {
	case change >= 2:
		return ScoreExcellent
	case change == 1:
		return ScoreHigh
	case change == 0:
		return ScoreMedium - 1
	case change == -1:
		return ScoreMinimal
	default:
		return ScoreNone
	}
}

func ScoreAccion(action string) int {
	if action == "" {
		return ScoreMedium - 1
	}

	a := strings.ToLower(strings.TrimSpace(action))

	if strings.Contains(a, "raised") ||
		strings.Contains(a, "upgrade") ||
		strings.Contains(a, "outperform") {
		return ScoreExcellent
	}

	if strings.Contains(a, "reiterated") ||
		strings.Contains(a, "maintains") {
		return ScoreHigh - 1
	}

	if strings.Contains(a, "neutral") ||
		strings.Contains(a, "hold") {
		return ScoreMedium - 1
	}

	if strings.Contains(a, "lowered") ||
		strings.Contains(a, "downgrade") {
		return ScoreMinimal
	}

	if strings.Contains(a, "underperform") ||
		strings.Contains(a, "sell") {
		return ScoreNone
	}

	return ScoreMedium - 1
}

func ScoreFrescura(publishedAt time.Time) int {
	now := time.Now()
	days := int(now.Sub(publishedAt).Hours() / 24)

	switch {
	case days <= FrescuraDays7:
		return ScoreExcellent
	case days <= FrescuraDays14:
		return ScoreHigh
	case days <= FrescuraDays30:
		return ScoreMedium
	case days <= FrescuraDays60:
		return ScoreLow
	case days <= FrescuraDays90:
		return ScoreMinimal
	default:
		return ScoreNone
	}
}

func ClassifyRecommendation(score float64) string {
	switch {
	case score >= ScoreThresholdStrongBuy:
		return ClassificationStrongBuy
	case score >= ScoreThresholdBuy:
		return ClassificationBuy
	case score >= ScoreThresholdHold:
		return ClassificationHold
	case score >= ScoreThresholdConsider:
		return ClassificationConsider
	default:
		return ClassificationAvoid
	}
}

func GenerateReason(rec models.StockRecommendation) string {
	var parts []string

	if rec.Potencial >= PotencialHigh {
		parts = append(parts, fmt.Sprintf("Alto potencial de crecimiento (%.1f%%)", rec.Potencial))
	} else if rec.Potencial >= PotencialLow {
		parts = append(parts, fmt.Sprintf("Potencial de crecimiento moderado (%.1f%%)", rec.Potencial))
	} else if rec.Potencial > 0 {
		parts = append(parts, fmt.Sprintf("Potencial de crecimiento bajo (%.1f%%)", rec.Potencial))
	} else {
		parts = append(parts, "Sin crecimiento esperado")
	}

	switch rec.RatingChange {
	case RatingChangeUpgraded:
		parts = append(parts, "con mejora en rating")
	case RatingChangeDowngraded:
		parts = append(parts, "con deterioro en rating")
	case RatingChangeMaintained:
		parts = append(parts, "manteniendo rating")
	}

	if rec.DaysOld <= FrescuraDays7 {
		parts = append(parts, "información muy reciente")
	} else if rec.DaysOld <= FrescuraDays30 {
		parts = append(parts, "información reciente")
	} else if rec.DaysOld <= FrescuraDays90 {
		parts = append(parts, fmt.Sprintf("actualizado hace %d días", rec.DaysOld))
	}

	if len(parts) > 0 {
		return strings.Join(parts, ", ")
	}

	return "Sin información suficiente para generar recomendación"
}

func GetRatingChange(priorRating, currentRating string) string {
	if priorRating == "" || currentRating == "" {
		return RatingChangeNoChange
	}

	prior := NormalizeRating(priorRating)
	current := NormalizeRating(currentRating)

	if current < prior {
		return RatingChangeUpgraded
	} else if current > prior {
		return RatingChangeDowngraded
	}
	return RatingChangeMaintained
}
