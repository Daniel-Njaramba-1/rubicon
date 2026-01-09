package models

import "time"

type Brand struct {
	ID				int			`db:"id" json:"id"`
	Name			string		`db:"name" json:"name"`
	CreatedAt		time.Time	`db:"created_at" json:"created_at"`
	UpdatedAt		time.Time	`db:"updated_at" json:"updated_at"`
}

type Category struct {
	ID			int			`db:"id" json:"id"`
	Name		string		`db:"name" json:"name"`
	CreatedAt	time.Time	`db:"created_at" json:"created_at"`
	UpdatedAt	time.Time	`db:"updated_at" json:"updated_at"`
}

type Product struct {
	ID          int       `json:"id" db:"id"`
	CategoryID  int       `json:"category_id" db:"category_id"`
	BrandID     int       `json:"brand_id" db:"brand_id"`
	Name        string    `json:"name" db:"name"`
	Description *string   `json:"description" db:"description"`
	IsAvailable bool      `json:"is_available" db:"is_available"`
	Attributes  JSONB	  `json:"attributes" db:"attributes"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

// 1 Product -> 1 Image
type ProductImage struct {
	ID           int       `json:"id" db:"id"`
	ProductID    int       `json:"product_id" db:"product_id"`
	ImageURL     *string    `json:"image_url" db:"image_url"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time `json:"updated_at" db:"updated_at"`
}

type ProductPricing struct {
	ID               int     `json:"id" db:"id"`
	ProductID        int     `json:"product_id" db:"product_id"`
	BasePrice        *float64 `json:"base_price" db:"base_price"`
	UpdatedAt        time.Time `json:"updated_at" db:"updated_at"`
}

type ProductMetrics struct {
	ID               int     `json:"id" db:"id"`
	ProductID        int     `json:"product_id" db:"product_id"`
	AverageRating    float64 `json:"average_rating" db:"average_rating"`
	ReviewCount      int     `json:"review_count" db:"review_count"`
	TotalSalesCount  int     `json:"total_sales_count" db:"total_sales_count"`
	TotalRevenue     float64 `json:"total_revenue" db:"total_revenue"`
	SalesVelocity7d  float64 `json:"sales_velocity_7d" db:"sales_velocity_7d"`
	SalesVelocity30d float64 `json:"sales_velocity_30d" db:"sales_velocity_30d"`
	CategoryRank     *int    `json:"category_rank" db:"category_rank"`
	UpdatedAt        time.Time `json:"updated_at" db:"updated_at"`
}

type Stock struct {
	ID               int        `json:"id" db:"id"`
	ProductID        int        `json:"product_id" db:"product_id"`
	Quantity         int        `json:"quantity" db:"quantity"`
	LastRestockedAt  *time.Time `json:"last_restocked_at" db:"last_restocked_at"`
	UpdatedAt        time.Time  `json:"updated_at" db:"updated_at"`
}

type StockChanges struct {
	ID             int       `json:"id" db:"id"`
	ProductID      int       `json:"product_id" db:"product_id"`
	Action 		   string 	 `json:"action" db:"action"`
	QuantityChange int       `json:"quantity_change" db:"quantity_change"`
	QuantityAfter  *int      `json:"quantity_after" db:"quantity_after"`
	CreatedAt      time.Time `json:"created_at" db:"created_at"`
}

type PriceRecommendation struct {
	ID         int        `json:"id" db:"id"`
	ProductID  int        `json:"product_id" db:"product_id"`
	MedianPrice *float64  `json:"median_price" db:"median_price"`
	MinPrice   *float64   `json:"min_price" db:"min_price"`
	MaxPrice   *float64   `json:"max_price" db:"max_price"`
	CreatedAt  time.Time  `json:"created_at" db:"created_at"`
}

type SERPResult struct {
	ID                   int        `json:"id" db:"id"`
	ProductID            int        `json:"product_id" db:"product_id"`
	PriceRecommendationID int       `json:"price_recommendation_id" db:"price_recommendation_id"`
	Title                *string    `json:"title" db:"title"`
	Snippet              *string    `json:"snippet" db:"snippet"`
	Link                 *string    `json:"link" db:"link"`
	Source               *string    `json:"source" db:"source"`
	ExtractedPrice       *float64   `json:"extracted_price" db:"extracted_price"`
	PriceConfidence      *float64   `json:"price_confidence" db:"price_confidence"`
	SearchQuery          *string    `json:"search_query" db:"search_query"`
	ScrapedAt            time.Time  `json:"scraped_at" db:"scraped_at"`
}

type PriceRecommendationDetail struct {
	ID          int        `json:"id" db:"id"`
	ProductID   int        `json:"product_id" db:"product_id"`
	MedianPrice *float64   `json:"median_price" db:"median_price"`
	MinPrice    *float64   `json:"min_price" db:"min_price"`
	MaxPrice    *float64   `json:"max_price" db:"max_price"`
	WeightedAverage *float64`json:"weighted_average" db:"weighted_average"`
	PriceCount     *int   `json:"price_count" db:"price_count"`
	AverageConfidence *float64 `json:"average_confidence" db:"average_confidence"`
	HighConfidenceCount *float64  `json:"high_confidence_count" db:"high_confidence_count"`
	CalculationMethod *string `json:"calculation_method" db:"calculation_method"` 
	CreatedAt   time.Time  `json:"created_at" db:"created_at"`
	SERPResults []SERPResult `json:"serp_results,omitempty"`
}

type DashboardProductCard struct {
	ProductID		int		 `db:"product_id" json:"product_id"`
	ProductName   	string   `db:"product_name" json:"product_name"`
	CategoryName  	string   `db:"category_name" json:"category_name"`
	BrandName     	string   `db:"brand_name" json:"brand_name"`
	ImageURL      	*string  `db:"image_url" json:"image_url"`
	BasePrice     	*float64 `db:"base_price" json:"base_price"`
	Quantity      	*int     `db:"quantity" json:"quantity"`
	IsAvailable     bool      `json:"is_available" db:"is_available"`
	AverageRating 	*float64 `db:"average_rating" json:"average_rating"`
}

type DashboardProductPage struct {
	Cards      []*DashboardProductCard `json:"cards"`
	Page       int                     `json:"page"`
	PerPage    int                     `json:"per_page"`
	Total      int                     `json:"total"`
	TotalPages int                     `json:"total_pages"`
	HasNext    bool                    `json:"has_next"`
	HasPrev    bool                    `json:"has_prev"`
}

type DashboardProductDetails struct {
	ID          	int       `json:"id" db:"id"`
	CategoryID  	int       `json:"category_id" db:"category_id"`
	CategoryName 	string    `db:"category_name" json:"category_name"`
	BrandID     	int       `json:"brand_id" db:"brand_id"`
	BrandName       string    `db:"brand_name" json:"brand_name"`
	Name        	string    `json:"name" db:"name"`
	Description 	*string   `json:"description" db:"description"`
	IsAvailable 	bool      `json:"is_available" db:"is_available"`
	Attributes      JSONB	  `json:"attributes" db:"attributes"`
	CreatedAt   	time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   	time.Time `json:"updated_at" db:"updated_at"`
	ImageURL         *string   `db:"image_url" json:"image_url"`
	BasePrice        *float64  `db:"base_price" json:"base_price"`
	Quantity         *int      `db:"quantity" json:"quantity"`
	LastRestockedAt  *time.Time `db:"last_restocked_at" json:"last_restocked_at"`
	AverageRating    *float64  `db:"average_rating" json:"average_rating"`
	ReviewCount      *int      `db:"review_count" json:"review_count"`
	TotalSalesCount  *int      `db:"total_sales_count" json:"total_sales-count"`
	TotalRevenue     *float64  `db:"total_revenue" json:"total_revenue"`
	SalesVelocity7d  *float64  `db:"sales_velocity_7d" json:"sales_velocity_7d"`
	SalesVelocity30d *float64  `db:"sales_velocity_30d" json:"sales_velocity_30d"`
	CategoryRank     *int      `db:"category_rank" json:"category_rank"`
}

type ShopProductCard struct {
	ProductID			int		 	`db:"product_id" json:"product_id"`
	ProductName   		string   	`db:"product_name" json:"product_name"`
	CategoryName  		string   	`db:"category_name" json:"category_name"`
	BrandName     		string   	`db:"brand_name" json:"brand_name"`
	ImageURL      		*string  	`db:"image_url" json:"image_url"`
	BasePrice     		*float64 	`db:"base_price" json:"base_price"`
	Quantity      		*int     	`db:"quantity" json:"quantity"`
	IsAvailable     	bool      	`json:"is_available" db:"is_available"`
	AverageRating 		*float64 	`db:"average_rating" json:"average_rating"`
	HasDiscount			bool 		`db:"has_discount" json:"has_discount"`
	DiscountType        *string      `db:"discount_type" json:"discount_type"`
	DiscountPercentage	*float64	`db:"discount_percentage" json:"discount_percentage"`
	DiscountedPrice		*float64	`db:"discounted_price" json:"discounted_price"`
	DiscountExpiry      *time.Time 	`db:"expires_at" json:"expires_at"`
	InBundle            bool        `db:"in_bundle" json:"in_bundle"`
	BundleID            *int        `db:"bundle_id" json:"bundle_id"`
	BundleDiscount      *float64    `db:"bundle_discount" json:"bundle_discount"`
	DiscountPriority    *int        `db:"discount_priority" json:"discount_priority"`
	BundlePriority      *int        `db:"bundle_priority" json:"bundle_priority"`
	SalesVelocity       *float64    `db:"sales_velocity" json:"sales_velocity"`
	CreatedAt   	time.Time `json:"created_at" db:"created_at"`
}

type BundleProduct struct {
	ProductID   int      `db:"product_id" json:"product_id"`
	ProductName string   `db:"product_name" json:"product_name"`
	ImageURL    *string  `db:"image_url" json:"image_url"`
	BasePrice   float64 `db:"base_price" json:"base_price"`
}

type ShopProductBundle struct {
	BundleID           int              `json:"bundle_id"`
	DiscountType       string           `json:"discount_type"`
	DiscountPercentage float64          `json:"discount_percentage"`
	Products           []BundleProduct  `json:"products"`
	OriginalTotal      float64          `json:"original_total"`
	DiscountAmount     float64          `json:"discount_amount"`
	FinalTotal         float64         `json:"final_total"`
    IsActive           bool            `json:"is_active"`
    ExpiresAt          *time.Time      `json:"expires_at,omitempty"`
    CreatedAt          time.Time       `json:"created_at"`
}

type ShopProductPage struct {
	Cards      []*ShopProductCard   `json:"cards"`
	Page       int                  `json:"page"`
	PerPage    int                  `json:"per_page"`
	Total      int                  `json:"total"`
	TotalPages int                  `json:"total_pages"`
	HasNext    bool                 `json:"has_next"`
	HasPrev    bool                 `json:"has_prev"`
	SearchID   *int                 `json:"search_id,omitempty"` // Add this field
}

type ShopProductDetails struct {
	ID          		int      	`json:"id" db:"id"`
	CategoryID  		int       	`json:"category_id" db:"category_id"`
	CategoryName 		string    	`db:"category_name" json:"category_name"`
	BrandID     		int       	`json:"brand_id" db:"brand_id"`
	BrandName       	string    	`db:"brand_name" json:"brand_name"`
	Name        		string    	`json:"name" db:"name"`
	Description 		*string   	`json:"description" db:"description"`
	IsAvailable 		bool      	`json:"is_available" db:"is_available"`
	Attributes  		JSONB	  	`json:"attributes" db:"attributes"`
	CreatedAt   		time.Time 	`json:"created_at" db:"created_at"`
	UpdatedAt   		time.Time 	`json:"updated_at" db:"updated_at"`
	ImageURL         	*string   	`db:"image_url" json:"image_url"`
	BasePrice        	*float64  	`db:"base_price" json:"base_price"`
	InStock 			bool        `db:"in_stock" json:"in_stock"`
	AverageRating    	*float64  	`db:"average_rating" json:"average_rating"`
	ReviewCount      	*int        `db:"review_count" json:"review_count"`
	HasDiscount			bool 		`db:"has_discount" json:"has_discount"`
	DiscountType        string      `db:"discount_type" json:"discount_type"`
	DiscountPercentage	*float64	`db:"discount_percentage" json:"discount_percentage"`
	DiscountedPrice		*float64	`db:"discounted_price" json:"discounted_price"`
	DiscountReason      *string		`db:"discount_reason" json:"discount_reason"`
	DiscountExpiresAt   *time.Time	`db:"discount_expires_at" json:"discount_expires_at"`
	
	Reviews 			[]Review    `json:"reviews"`
	SearchID   *int                 `json:"search_id,omitempty"` // Add this field
}

