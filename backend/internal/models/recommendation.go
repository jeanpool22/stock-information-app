package models

type StockRecommendation struct {
	Stock          *Stock                `json:"stock"`
	Score          float64               `json:"score"`
	Potencial      float64               `json:"potencial"`
	RatingChange   string                `json:"rating_change"`
	DaysOld        int                   `json:"days_old"`
	Recommendation string                `json:"recommendation"`
	Reason         string                `json:"reason"`
	Metrics        RecommendationMetrics `json:"metrics"`
}

type RecommendationMetrics struct {
	ScorePotencial int `json:"score_potencial"`
	ScoreRating    int `json:"score_rating"`
	ScoreAccion    int `json:"score_accion"`
	ScoreFrescura  int `json:"score_frescura"`
}

type RecommendationStats struct {
	TotalAnalyzed int     `json:"total_analyzed"`
	TotalEligible int     `json:"total_eligible"`
	AverageScore  float64 `json:"average_score"`
	GeneratedAt   string  `json:"generated_at"`
}
