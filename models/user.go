package models

import (
	"time"
)

type Admin struct {
	ID              int       `db:"id" json:"id"`
	Username        string    `db:"username" json:"username"`
	Email           string    `db:"email" json:"email"`
	PasswordHash    string    `db:"password_hash" json:"-"`
	Password        string    `db:"-" json:"password"`
	IsActive        bool      `db:"is_active" json:"is_active"`
	EmailVerifiedAt time.Time `db:"email_verified_at" json:"email_verified_at"`
	CreatedAt       time.Time `db:"created_at" json:"created_at"`
	UpdatedAt       time.Time `db:"updated_at" json:"updated_at"`
}

type Customer struct {
	ID              int       `db:"id" json:"id"`
	Username        string    `db:"username" json:"username"`
	Email           string    `db:"email" json:"email"`
	PasswordHash    string    `db:"password_hash" json:"-"`
	Password        string    `db:"-" json:"password"`
	IsActive        bool      `db:"is_active" json:"is_active"`
	EmailVerifiedAt time.Time `db:"email_verified_at" json:"email_verified_at"`
	CreatedAt       time.Time `db:"created_at" json:"created_at"`
	UpdatedAt       time.Time `db:"updated_at" json:"updated_at"`
}

type CustomerProfile struct {
	ID         int       `json:"id" db:"id"`
	CustomerID int       `json:"customer_id" db:"customer_id"`
	Firstname  *string   `json:"firstname" db:"firstname"`
	Lastname   *string   `json:"lastname" db:"lastname"`
	Phone      *string   `json:"phone" db:"phone"`
	Address    *string   `json:"address" db:"address"`
	CreatedAt  time.Time `json:"created_at" db:"created_at"`
	UpdatedAt  time.Time `json:"updated_at" db:"updated_at"`
}

type Review struct {
	ID         int       `json:"id" db:"id"`
	CustomerID int       `json:"customer_id" db:"customer_id"`
	ProductID  int       `json:"product_id" db:"product_id"`
	Rating     float64   `json:"rating" db:"rating"`
	Comment    *string   `json:"comment" db:"comment"`
	CreatedAt  time.Time `json:"created_at" db:"created_at"`
	UpdatedAt  time.Time `json:"updated_at" db:"updated_at"`
}

type WishlistItem struct {
	ID         int       `json:"id" db:"id"`
	CustomerID int       `json:"customer_id" db:"customer_id"`
	ProductID  int       `json:"product_id" db:"product_id"`
	CreatedAt  time.Time `json:"created_at" db:"created_at"`
}

type CustomerPageView struct {
	ID                          int       `json:"id" db:"id"`
	CustomerID                  int       `json:"customer_id" db:"customer_id"`
	ProductID                   int       `json:"product_id" db:"product_id"`
	ImagesViewedCount           int       `json:"images_viewed_count" db:"images_viewed_count"`
	BounceRate                  bool      `json:"bounce_rate" db:"bounce_rate"`
	TimeSpentOnReviews          *int      `json:"time_spent_on_reviews" db:"time_spent_on_reviews"`
	TimeSpentOnImages           *int      `json:"time_spent_on_images" db:"time_spent_on_images"`
	TotalTimeSpentOnProductPage *int      `json:"total_time_spent_on_product_page" db:"total_time_spent_on_product_page"`
	CreatedAt                   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt                   time.Time `json:"updated_at" db:"updated_at"`
}

type CustomerSearchQuery struct {
	ID           int       `json:"id" db:"id"`
	CustomerID   int       `json:"customer_id" db:"customer_id"`
	Query        string    `json:"query" db:"query"`
	ResultsCount *int      `json:"results_count" db:"results_count"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
}

type CustomerSearchClick struct {
	ID         int       `json:"id" db:"id"`
	CustomerID int       `json:"customer_id" db:"customer_id"`
	SearchID   int       `json:"search_id" db:"search_id"`
	ProductID  int       `json:"product_id" db:"product_id"`
	CreatedAt  time.Time `json:"created_at" db:"created_at"`
}

type CustomerRanking struct {
	ID         int `json:"id" db:"id"`
	CustomerID int `json:"customer_id" db:"customer_id"`
	ProductID  int `json:"product_id" db:"product_id"`

	// Wishlist engagement metrics
	WishlistDurationDays int     `json:"wishlist_duration_days" db:"wishlist_duration_days"`
	WishlistViews        int     `json:"wishlist_views" db:"wishlist_views"`
	WishlistScore        float64 `json:"wishlist_score" db:"wishlist_score"`
	WishlistRank         *int    `json:"wishlist_rank" db:"wishlist_rank"`

	// Search interest metrics
	SearchFrequency int     `json:"search_frequency" db:"search_frequency"`
	SearchRecency   int     `json:"search_recency" db:"search_recency"`
	SearchClickRate float64 `json:"search_click_rate" db:"search_click_rate"`
	SearchScore     float64 `json:"search_score" db:"search_score"`
	SearchRank      *int    `json:"search_rank" db:"search_rank"`

	// Page engagement metrics
	TotalTimeSpent int     `json:"total_time_spent" db:"total_time_spent"`
	PageViewCount  int     `json:"page_view_count" db:"page_view_count"`
	TimeScore      float64 `json:"time_score" db:"time_score"`
	TimeRank       *int    `json:"time_rank" db:"time_rank"`

	// Combined metrics
	CompositeInterestScore float64 `json:"composite_interest_score" db:"composite_interest_score"`
	InterestPercentile     *int    `json:"interest_percentile" db:"interest_percentile"`
	DiscountTier           string  `json:"discount_tier" db:"discount_tier"`

	LastCalculated time.Time `json:"last_calculated" db:"last_calculated"`
}

type CustomerPurchaseFrequency struct {
	ID                          int        `json:"id" db:"id"`
	CustomerID                  int        `json:"customer_id" db:"customer_id"`
	ProductID                   int        `json:"product_id" db:"product_id"`
	PurchaseCount               int        `json:"purchase_count" db:"purchase_count"`
	FirstPurchaseAt             *time.Time `json:"first_purchase_at" db:"first_purchase_at"`
	LastPurchaseAt              *time.Time `json:"last_purchase_at" db:"last_purchase_at"`
	AverageDaysBetweenPurchases *float64   `json:"average_days_between_purchases" db:"average_days_between_purchases"`
	FrequencyScore              *float64   `json:"frequency_score" db:"frequency_score"`
	FrequencyRank           	int        `json:"frequency_rank" db:"frequency_rank"`
	FrequencyRankPercentile     *float64   `json:"frequency_rank_percentile" db:"frequency_rank_percentile"`
	UpdatedAt                   time.Time  `json:"updated_at" db:"updated_at"`
}

type DashboardCustomerRow struct {
	CustomerID      int     `json:"customer_id" db:"customer_id"`
	Username        string  `json:"username" db:"username"`
	Email           string  `json:"email" db:"email"`
	Firstname       *string `json:"firstname" db:"firstname"`
	Lastname        *string `json:"lastname" db:"lastname"`
	Phone           *string `json:"phone" db:"phone"`
	IsActive        bool    `json:"is_active" db:"is_active"`
	EmailVerifiedAt *string `json:"email_verified_at" db:"email_verified_at"`
	TotalOrders     int     `json:"total_orders" db:"total_orders"`
	TotalSpent      float64 `json:"total_spent" db:"total_spent"`
	ReviewsWritten  int     `json:"reviews_written" db:"reviews_written"`
	WishlistItems   int     `json:"wishlist_items" db:"wishlist_items"`
	JoinDate        string  `json:"join_date" db:"join_date"`
}

type DashboardCustomerPage struct {
	Rows       []*DashboardCustomerRow `json:"rows"`
	Page       int                     `json:"page"`
	PerPage    int                     `json:"per_page"`
	Total      int                     `json:"total"`
	TotalPages int                     `json:"total_pages"`
	HasNext    bool                    `json:"has_next"`
	HasPrev    bool                    `json:"has_prev"`
}

type CustomerDetail struct {
	ID              int        `json:"id" db:"id"`
	Username        string     `json:"username" db:"username"`
	Email           string     `json:"email" db:"email"`
	IsActive        bool       `json:"is_active" db:"is_active"`
	EmailVerifiedAt *time.Time `json:"email_verified_at" db:"email_verified_at"`
	CreatedAt       time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at" db:"updated_at"`

	// Profile data
	Firstname *string `json:"firstname" db:"firstname"`
	Lastname  *string `json:"lastname" db:"lastname"`
	Phone     *string `json:"phone" db:"phone"`
	Address   *string `json:"address" db:"address"`

	// Purchase behavior
	PurchaseFrequency     []CustomerPurchaseFrequency `json:"purchase_frequency"`
	TotalOrders           int                         `json:"total_orders"`
	TotalSpent            float64                     `json:"total_spent"`
	AverageOrderValue     float64                     `json:"average_order_value"`
	DaysSinceLastPurchase *int                        `json:"days_since_last_purchase"`

	// Engagement behavior
	PageViews      []ProductEngagement `json:"page_views"`
	SearchQueries  []SearchBehavior    `json:"search_queries"`
	WishlistItems  []WishlistBehavior  `json:"wishlist_items"`
	ReviewsWritten int                 `json:"reviews_written"`

	// Interest rankings
	InterestRankings []CustomerRanking `json:"interest_rankings"`
	DiscountsOffered int               `json:"discounts_offered"`
	DiscountsUsed    int               `json:"discounts_used"`
}

type ProductEngagement struct {
	ProductID          int       `json:"product_id" db:"product_id"`
	ProductName        string    `json:"product_name" db:"product_name"`
	ViewCount          int       `json:"view_count" db:"view_count"`
	TotalTimeSpent     int       `json:"total_time_spent" db:"total_time_spent"`
	AvgTimePerView     float64   `json:"avg_time_per_view" db:"avg_time_per_view"`
	ImagesViewedCount  int       `json:"images_viewed_count" db:"images_viewed_count"`
	TimeSpentOnReviews *int      `json:"time_spent_on_reviews" db:"time_spent_on_reviews"`
	TimeSpentOnImages  *int      `json:"time_spent_on_images" db:"time_spent_on_images"`
	BounceRate         float64   `json:"bounce_rate" db:"bounce_rate"`
	LastViewedAt       time.Time `json:"last_viewed_at" db:"last_viewed_at"`
}

type SearchBehavior struct {
	Query              string    `json:"query" db:"query"`
	SearchCount        int       `json:"search_count" db:"search_count"`
	ClicksCount        int       `json:"clicks_count" db:"clicks_count"`
	ClickThroughRate   float64   `json:"click_through_rate" db:"click_through_rate"`
	MostClickedProduct *string   `json:"most_clicked_product" db:"most_clicked_product"`
	LastSearchDate     time.Time `json:"last_search_date" db:"last_search_date"`
}

type WishlistBehavior struct {
	ProductID       int       `json:"product_id" db:"product_id"`
	ProductName     string    `json:"product_name" db:"product_name"`
	AddedAt         time.Time `json:"added_at" db:"added_at"`
	DaysInWishlist  int       `json:"days_in_wishlist" db:"days_in_wishlist"`
	ViewsSinceAdded int       `json:"views_since_added" db:"views_since_added"`
	HasPurchased    bool      `json:"has_purchased" db:"has_purchased"`
}
