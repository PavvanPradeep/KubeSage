package prediction

// RiskLevel represents the overall deployment risk.
type RiskLevel string

const (
	RiskLow      RiskLevel = "LOW"
	RiskMedium   RiskLevel = "MEDIUM"
	RiskHigh     RiskLevel = "HIGH"
	RiskCritical RiskLevel = "CRITICAL"
)

// RiskFactor is a single contributing factor to the overall risk score.
type RiskFactor struct {
	Category    string    `json:"category"`
	Description string    `json:"description"`
	Risk        RiskLevel `json:"risk"`
}

// PredictionResult is the output of the risk prediction engine.
type PredictionResult struct {
	OverallRisk RiskLevel    `json:"overall_risk"`
	Factors     []RiskFactor `json:"factors"`
}
