package models

import (
	"database/sql"
	"time"

	"github.com/lib/pq"
)

// Cart represents a customer's shopping cart with pricing calculations
type Cart struct {
	CustomerID         int                   `json:"customer_id"`
	Items              []CartItem        `json:"items"`
	AvailableBundles   []CartBundle          `json:"available_bundles,omitempty"`
	SubtotalBeforeDiscount float64           `json:"subtotal_before_discount"`
	TotalDiscountAmount    float64           `json:"total_discount_amount"`
	TotalAmount            float64           `json:"total_amount"`
	ItemCount              int               `json:"item_count"`
	HasDiscounts           bool              `json:"has_discounts"`
}

type CartItem struct {
	ID          int       `json:"id" db:"id"`
	CustomerID  int       `json:"customer_id" db:"customer_id"`
	ProductID   int       `json:"product_id" db:"product_id"`
	Quantity    int       `json:"quantity" db:"quantity"`
	IsProcessed bool      `json:"is_processed" db:"is_processed"`
	AddedAt     time.Time `json:"added_at" db:"added_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`

	ProductName      string   `db:"product_name" json:"product_name"`
	ProductImage     *string  `db:"product_image" json:"product_image"`
	ProductBasePrice *float64 `db:"product_base_price" json:"product_base_price"`
	ProductStock     *int     `db:"product_stock" json:"product_stock"`
	
	// Dynamic pricing fields
	HasDiscount        bool     `db:"has_discount" json:"has_discount"`
	DiscountPercentage *float64 `db:"discount_percentage" json:"discount_percentage"`
	DiscountedPrice    *float64 `db:"discounted_price" json:"discounted_price"`
	DiscountReason     *string  `db:"discount_reason" json:"discount_reason"`
	DiscountExpiresAt  *time.Time `db:"discount_expires_at" json:"discount_expires_at"`
	
	// Calculated fields
	ItemTotal float64 `json:"item_total"`
}

// CartBundle represents bundles available for items currently in cart
type CartBundle struct {
	BundleID           int                   `json:"bundle_id"`
	ProductIDs         []int                 `json:"product_ids"`
	
	DiscountPercentage float64               `json:"discount_percentage"`
	DiscountType       string                `json:"discount_type"`
	OriginalTotal      float64               `json:"original_total"`
	DiscountedTotal    float64               `json:"discounted_total"`
	SavingsAmount      float64               `json:"savings_amount"`
	
	Products           []CartBundleProduct   `json:"products"`
	IsApplicable       bool                  `json:"is_applicable"` // All products in cart
}

// CartBundleProduct represents a product within a cart bundle
type CartBundleProduct struct {
	ProductID     int      `json:"product_id"`
	ProductName   string   `json:"product_name"`
	ImageURL      *string  `json:"image_url"`
	BasePrice     *float64 `json:"base_price"`
	IsInCart      bool     `json:"is_in_cart"`
	CartQuantity  int      `json:"cart_quantity,omitempty"`
}

type Order struct {
	ID                    	int           	`json:"id" db:"id"`
	
	CustomerID             	int				`json:"customer_id" db:"customer_id"`
	CustomerEmail 			string 			`json:"customer_email" db:"customer_email"`
	CustomerName  			string 			`json:"customer_name" db:"customer_name"`
	CustomerAddress  		string 			`json:"customer_address" db:"customer_address"`
	
	Status                 	string          `json:"status" db:"status"`
	SubtotalBeforeDiscount 	float64         `json:"subtotal_before_discount" db:"subtotal_before_discount"`
	TotalDiscountAmount    	float64         `json:"total_discount_amount" db:"total_discount_amount"`
	TotalAmount            	float64         `json:"total_amount" db:"total_amount"`
	CreatedAt              	time.Time 		`json:"created_at" db:"created_at"`
	UpdatedAt              	time.Time		`json:"updated_at" db:"updated_at"`
	
	// Related data
	SingleItems            	[]OrderItem     `json:"single_items"`
	BundleItems            	[]OrderBundle  	`json:"bundle_items"`
	Payment                	*Payment      	`json:"payment,omitempty"`
	TotalItemsCount        	int             `json:"total_items_count"`
	TotalSavings           	float64        	`json:"total_savings"`
}

type OrderItem struct {
	ID                int            `json:"id" db:"id"`
	OrderID           int            `json:"order_id" db:"order_id"`
	ProductID         int            `json:"product_id" db:"product_id"`
	ProductName       string         `json:"product_name" db:"product_name"`
	ProductImage      *string        `json:"product_image" db:"product_image"`
	Quantity          int            `json:"quantity" db:"quantity"`
	UnitPrice         float64        `json:"unit_price" db:"unit_price"`
	OriginalUnitPrice float64        `json:"original_unit_price" db:"original_unit_price"`
	DiscountID        sql.NullInt64  `json:"discount_id,omitempty" db:"discount_id"`
	DiscountAmount    float64        `json:"discount_amount" db:"discount_amount"`
	DiscountType      *string        `json:"discount_type,omitempty" db:"discount_type"`
	DiscountReason    *string        `json:"discount_reason,omitempty" db:"discount_reason"`
	LineTotal         float64        `json:"line_total" db:"line_total"`
	CreatedAt         time.Time      `json:"created_at" db:"created_at"`
}

type OrderBundle struct {
	ID                   int       `json:"id" db:"id"`
	OrderID              int       `json:"order_id" db:"order_id"`
	BundleID             int       `json:"bundle_id" db:"bundle_id"`
	DiscountID           int       `json:"discount_id" db:"discount_id"`
	BundleOriginalTotal  float64   `json:"bundle_original_total" db:"bundle_original_total"`
	BundleDiscountAmount float64   `json:"bundle_discount_amount" db:"bundle_discount_amount"`
	BundleFinalTotal     float64   `json:"bundle_final_total" db:"bundle_final_total"`
	CreatedAt            time.Time `json:"created_at" db:"created_at"`

	Products             []OrderBundleProducts
}

type OrderBundleProducts struct {
	ID                int       `json:"id" db:"id"`
	OrderBundleID     int       `json:"order_bundle_id" db:"order_bundle_id"`
	ProductID         int       `json:"product_id" db:"product_id"`
	Quantity          int       `json:"quantity" db:"quantity"`
	UnitPrice         float64   `json:"unit_price" db:"unit_price"`
	LineTotal         float64   `json:"line_total" db:"line_total"`
	CreatedAt         time.Time `json:"created_at" db:"created_at"`
}

type Payment struct {
	ID            int            `json:"id" db:"id"`
	OrderID       int            `json:"order_id" db:"order_id"`
	PaymentMethod string         `json:"payment_method" db:"payment_method"`
	Amount        float64        `json:"amount" db:"amount"`
	Status        string         `json:"status" db:"status"`
	TransactionID sql.NullString `json:"transaction_id,omitempty" db:"transaction_id"`
	CreatedAt     time.Time      `json:"created_at" db:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at" db:"updated_at"`
}

type Sale struct {
	ID             int            `json:"id" db:"id"`
	OrderID        int            `json:"order_id" db:"order_id"`
	ProductID      int            `json:"product_id" db:"product_id"`
	SaleType       string         `json:"sale_type" db:"sale_type"` // single | bundle
	Quantity       int            `json:"quantity" db:"quantity"`
	UnitPrice      float64        `json:"unit_price" db:"unit_price"`
	DiscountApplied bool          `json:"discount_applied" db:"discount_applied"`
	DiscountAmount float64        `json:"discount_amount" db:"discount_amount"`
	FinalUnitPrice float64        `json:"final_unit_price" db:"final_unit_price"`
	LineTotal      float64        `json:"line_total" db:"line_total"`
	DiscountData   pq.NullTime    `json:"discount_data,omitempty" db:"discount_data"` // JSONB
	CreatedAt      time.Time      `json:"created_at" db:"created_at"`
}





type BundleDiscountInfo struct {
		BundleID           int     `db:"bundle_id" json:"bundle_id"`
		ProductCount       int     `db:"product_count" json:"product_count"`
		OriginalTotal      float64 `db:"original_total" json:"original_total"`
		DiscountAmount     float64 `db:"discount_amount" json:"discount_amount"`
		DiscountPercentage float64 `db:"discount_percentage" json:"discount_percentage"`
		FinalTotal         float64 `db:"final_total" json:"final_total"`
	}

	type IndividualDiscountInfo struct {
		ProductID       int     `db:"product_id" json:"product_id"`
		ProductName     string  `db:"product_name" json:"product_name"`
		OriginalPrice   float64 `db:"original_price" json:"original_price"`
		DiscountAmount  float64 `db:"discount_amount" json:"discount_amount"`
		FinalPrice      float64 `db:"final_price" json:"final_price"`
	}