package models

import "time"

type BasketAffinity struct {
	ID               int        `json:"id" db:"id"`
	Products         JSONB      `json:"products" db:"product_ids"`
	Support          float64    `json:"support" db:"support"`
	Confidence       float64    `json:"confidence" db:"confidence"`
	Lift             *float64   `json:"lift" db:"lift"`
	TransactionCount *int       `json:"transaction_count" db:"transaction_count"`
	LastCalculated   *time.Time `json:"last_calculated" db:"last_calculated"`
	CreatedAt        time.Time  `json:"created_at" db:"created_at"`
}

type ProductBundle struct {
	ID                 int        `json:"id" db:"id"`
	ProductIDs         JSONB      `json:"product_ids" db:"product_ids"`
	AffinityRuleID     *int       `json:"affinity_rule_id" db:"affinity_rule_id"`
	DiscountPercentage float64    `json:"discount_percentage" db:"discount_percentage"`
	IsActive           bool       `json:"is_active" db:"is_active"`
	ExpiresAt          *time.Time `json:"expires_at" db:"expires_at"`
	CreatedAt          time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at" db:"updated_at"`
}

type DiscountType string

const (
	DiscountTypeCustomerRanking   DiscountType = "CUSTOMER_RANKING"
	DiscountTypePurchaseFrequency DiscountType = "PURCHASE_FREQUENCY"
	DiscountTypeBasketAffinity    DiscountType = "BASKET_AFFINITY"
	DiscountTypeClearance         DiscountType = "CLEARANCE"
	DiscountTypeFastVelocity      DiscountType = "FAST_VELOCITY"
)

type Discount struct {
	ID                 int         `json:"id" db:"id"`
	DiscountType       DiscountType `json:"discount_type" db:"discount_type"`
	DiscountPercentage float64     `json:"discount_percentage" db:"discount_percentage"`

	ProductID          *int        `json:"product_id" db:"product_id"`
	CustomerID         *int        `json:"customer_id" db:"customer_id"`

	BundleID           *int        `json:"bundle_id" db:"bundle_id"`
	ProductIDs         *JSONB      `json:"product_ids" db:"product_ids"`

	IsActive           bool        `json:"is_active" db:"is_active"`
	StartsAt           *time.Time  `json:"starts_at" db:"starts_at"`
	ExpiresAt          *time.Time  `json:"expires_at" db:"expires_at"`
	
	CreatedAt          time.Time   `json:"created_at" db:"created_at"`
	UpdatedAt          time.Time   `json:"updated_at" db:"updated_at"`
}


