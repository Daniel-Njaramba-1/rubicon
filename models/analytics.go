package models

import "time"

type ARIMAPrediction struct {
	ID                 int       `json:"id" db:"id"`
	ProductID          int       `json:"product_id" db:"product_id"`
	PredictionType     string    `json:"prediction_type" db:"prediction_type"`
	PredictedValue     float64   `json:"predicted_value" db:"predicted_value"`
	ConfidenceInterval JSONB     `json:"confidence_interval" db:"confidence_interval"`
	PredictionDate     time.Time `json:"prediction_date" db:"prediction_date"`
	CreatedAt          time.Time `json:"created_at" db:"created_at"`
}

type DiscountAnalytics struct {
	ID               int       `json:"id" db:"id"`
	DiscountType     string    `json:"discount_type" db:"discount_type"`
	TotalOffered     int       `json:"total_offered" db:"total_offered"`
	TotalUsed        int       `json:"total_used" db:"total_used"`
	ConversionRate   float64   `json:"conversion_rate" db:"conversion_rate"`
	RevenueGenerated float64   `json:"revenue_generated" db:"revenue_generated"`
	Date             time.Time `json:"date" db:"date"`
	CreatedAt        time.Time `json:"created_at" db:"created_at"`
}