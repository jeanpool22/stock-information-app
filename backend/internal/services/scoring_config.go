package services

const (
	DefaultRecommendationLimit = 10
	MinRecommendationLimit     = 1
	MaxRecommendationLimit     = 50
	MinRecommendationScore     = 0.0
	MaxRecommendationScore     = 10.0

	MaxStocksForAnalysis = 10000

	MaxDaysOldForEligibility = 90

	RatingSellThreshold = 5
)

const (
	WeightPotencial = 0.40
	WeightRating    = 0.25
	WeightAccion    = 0.20
	WeightFrescura  = 0.15
)

const (
	PotencialExcellent = 20.0
	PotencialHigh      = 15.0
	PotencialMedium    = 10.0
	PotencialLow       = 5.0
	PotencialMinimal   = 0.0
)

const (
	ScoreExcellent = 10
	ScoreHigh      = 8
	ScoreMedium    = 6
	ScoreLow       = 4
	ScoreMinimal   = 2
	ScoreNone      = 0
)

const (
	FrescuraDays7  = 7
	FrescuraDays14 = 14
	FrescuraDays30 = 30
	FrescuraDays60 = 60
	FrescuraDays90 = 90
)

const (
	RatingOutperform = 1
	RatingUpgrade    = 2
	RatingNeutral    = 3
	RatingDowngrade  = 4
	RatingSell       = 5
)

const (
	ClassificationStrongBuy = "Strong Buy"
	ClassificationBuy       = "Buy"
	ClassificationHold      = "Hold"
	ClassificationConsider  = "Consider"
	ClassificationAvoid     = "Avoid"
)

const (
	ScoreThresholdStrongBuy = 9.0
	ScoreThresholdBuy       = 7.0
	ScoreThresholdHold      = 5.0
	ScoreThresholdConsider  = 3.0
)

const (
	RatingChangeUpgraded   = "upgraded"
	RatingChangeDowngraded = "downgraded"
	RatingChangeMaintained = "maintained"
	RatingChangeNoChange   = "no_change"
)
