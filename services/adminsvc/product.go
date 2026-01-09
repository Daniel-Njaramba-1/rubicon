package adminsvc

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"math"
	"math/rand"
	"rubicon/models"
	"rubicon/util/logging"
	"strings"
	"time"

	"github.com/jmoiron/sqlx"
	_"github.com/lib/pq" // For PostgreSQL arrays
)

type ProductService struct {
	db *sqlx.DB
}

func NewProductService(db *sqlx.DB) *ProductService {
	return &ProductService{db: db}
}

// =============================================================================
// DISPLAY PRODUCTS
// =============================================================================

func (s *ProductService) GetProductCards(pageID int, perPage int, category string, brand string, search string) (*models.DashboardProductPage, error) {
	logging.Log.Channel("admin").Info("GetProductCards called: pageID=%d, perPage=%d, category=%s, brand=%s, search=%s", pageID, perPage, category, brand, search)

	offset := (pageID - 1) * perPage

	// Build WHERE clause with filters
	whereConditions := []string{}
	args := []any{}
	argIndex := 1

	if category != "" {
		whereConditions = append(whereConditions, fmt.Sprintf("c.name ILIKE $%d", argIndex))
		args = append(args, "%"+category+"%")
		argIndex++
	}

	if brand != "" {
		whereConditions = append(whereConditions, fmt.Sprintf("b.name ILIKE $%d", argIndex))
		args = append(args, "%"+brand+"%")
		argIndex++
	}

	if search != "" {
		whereConditions = append(whereConditions, fmt.Sprintf("p.name ILIKE $%d", argIndex))
		args = append(args, "%"+search+"%")
		argIndex++
	}

	whereClause := "1=1"
	if len(whereConditions) > 0 {
		whereClause = strings.Join(whereConditions, " AND ")
	}

	// Get total count
	countQuery := fmt.Sprintf(`
		SELECT COUNT(DISTINCT p.id)
		FROM products p
		LEFT JOIN categories c ON p.category_id = c.id
		LEFT JOIN brands b ON p.brand_id = b.id
		WHERE %s
	`, whereClause)

	var total int
	err := s.db.Get(&total, countQuery, args...)
	if err != nil {
		logging.Log.Channel("admin").Error("Failed to get total count: %v", err)
		return nil, fmt.Errorf("failed to get total count: %w", err)
	}
	
	// Get paginated data
	dataQuery := fmt.Sprintf(`
		SELECT 
			p.id as product_id,
			p.name as product_name,
			c.name as category_name,
			b.name as brand_name,
			pi.image_url,
			pp.base_price,
			s.quantity,
			p.is_available,
			pm.average_rating
		FROM products p
		LEFT JOIN categories c ON p.category_id = c.id
		LEFT JOIN brands b ON p.brand_id = b.id
		LEFT JOIN product_images pi ON p.id = pi.product_id
		LEFT JOIN product_pricing pp ON p.id = pp.product_id
		LEFT JOIN stocks s ON p.id = s.product_id
		LEFT JOIN product_metrics pm ON p.id = pm.product_id
		WHERE %s
		ORDER BY p.created_at DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, argIndex, argIndex+1)

	args = append(args, perPage, offset)

	var cards []*models.DashboardProductCard
	err = s.db.Select(&cards, dataQuery, args...)
	if err != nil {
		logging.Log.Channel("admin").Error("Failed to get product cards: %v", err)
		return nil, fmt.Errorf("failed to get product cards: %w", err)
	}

	totalPages := int(math.Ceil(float64(total) / float64(perPage)))

	result := &models.DashboardProductPage{
		Cards:      cards,
		Page:       pageID,
		PerPage:    perPage,
		Total:      total,
		TotalPages: totalPages,
		HasNext:    pageID < totalPages,
		HasPrev:    pageID > 1,
	}

	logging.Log.Channel("admin").Info("GetProductCards success: pageID=%d, total=%d, totalPages=%d", pageID, total, totalPages)

	return result, nil
}

// UpdateAllProductMetrics updates metrics for all products in the product_metrics table
func (s *ProductService) UpdateAllProductMetrics() error {
	// This query aggregates metrics for each product and upserts into product_metrics
	updateQuery := `
		INSERT INTO product_metrics (
			product_id,
			average_rating,
			review_count,
			total_sales_count,
			total_revenue,
			sales_velocity_7d,
			sales_velocity_30d,
			category_rank,
			updated_at
		)
		SELECT
			p.id as product_id,
			COALESCE(avg(r.rating), 0) as average_rating,
			COUNT(r.id) as review_count,
			COALESCE(SUM(s.quantity), 0) as total_sales_count,
			COALESCE(SUM(s.final_unit_price * s.quantity), 0) as total_revenue,
			COALESCE(SUM(CASE WHEN s.created_at >= NOW() - INTERVAL '7 days' THEN s.quantity ELSE 0 END), 0) as sales_velocity_7d,
			COALESCE(SUM(CASE WHEN s.created_at >= NOW() - INTERVAL '30 days' THEN s.quantity ELSE 0 END), 0) as sales_velocity_30d,
			NULL as category_rank, -- You can update this with a ranking query if needed
			NOW() as updated_at
		FROM products p
		LEFT JOIN reviews r ON p.id = r.product_id
		LEFT JOIN sales s ON p.id = s.product_id
		GROUP BY p.id
		ON CONFLICT (product_id) DO UPDATE SET
			average_rating = EXCLUDED.average_rating,
			review_count = EXCLUDED.review_count,
			total_sales_count = EXCLUDED.total_sales_count,
			total_revenue = EXCLUDED.total_revenue,
			sales_velocity_7d = EXCLUDED.sales_velocity_7d,
			sales_velocity_30d = EXCLUDED.sales_velocity_30d,
			category_rank = EXCLUDED.category_rank,
			updated_at = EXCLUDED.updated_at
	`
	_, err := s.db.Exec(updateQuery)
	if err != nil {
		return fmt.Errorf("failed to update all product metrics: %w", err)
	}
	return nil
}

// =============================================================================
// DISCOUNT GENERATION
// =============================================================================

// GenerateCustomerInterestDiscounts creates discounts for customers based on their interest rankings
func (s *ProductService) GenerateCustomerInterestDiscounts() error {
	logging.Log.Channel("admin").Info("GenerateCustomerInterestDiscounts started")

	tx, err := s.db.Beginx()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	// Get high-interest customer-product pairs
	query := `
		SELECT 
			cr.customer_id,
			cr.product_id,
			cr.discount_tier,
			cr.composite_interest_score
		FROM customer_rankings cr
		INNER JOIN products p ON cr.product_id = p.id
		WHERE cr.discount_tier IN ('high', 'medium') 
		AND p.is_available = true
		AND NOT EXISTS (
			SELECT 1 FROM discounts d 
			WHERE d.customer_id = cr.customer_id 
			AND d.product_id = cr.product_id 
			AND d.discount_type = 'CUSTOMER_RANKING' 
			AND d.is_active = true
		)
		ORDER BY cr.composite_interest_score DESC
		LIMIT 100
	`

	type customerInterest struct {
		CustomerID int    `db:"customer_id"`
		ProductID  int    `db:"product_id"`
		Tier       string `db:"discount_tier"`
		Score      float64 `db:"composite_interest_score"`
	}

	var interests []customerInterest
	err = tx.Select(&interests, query)
	if err != nil {
		logging.Log.Channel("admin").Error("Failed to fetch customer interests: %v", err)
		return fmt.Errorf("failed to get customer interests: %w", err)
	}

	logging.Log.Channel("admin").Info("Fetched %d customer interest records", len(interests))

	// Generate discounts based on interest tier
	for _, interest := range interests {

		logging.Log.Channel("admin").Debug(
			"Processing interest: customerID=%d, productID=%d, tier=%s, score=%.2f",
			interest.CustomerID, interest.ProductID, interest.Tier, interest.Score,
		)

		var discountPercentage float64
		var expiresAt time.Time

		switch interest.Tier {
		case "high":
			discountPercentage = 15.0 + (interest.Score/100)*5 // 15-20% based on score
			expiresAt = time.Now().AddDate(0, 0, 7) // 7 days
		case "medium":
			discountPercentage = 8.0 + (interest.Score/100)*4 // 8-12% based on score
			expiresAt = time.Now().AddDate(0, 0, 14) // 14 days
		default:
			continue
		}

		insertQuery := `
			INSERT INTO discounts (
				discount_type, discount_percentage, product_id, customer_id, 
				is_active, starts_at, expires_at
			) VALUES ($1, $2, $3, $4, true, CURRENT_TIMESTAMP, $5)
		`

		_, err = tx.Exec(insertQuery, 
			models.DiscountTypeCustomerRanking,
			discountPercentage,
			interest.ProductID,
			interest.CustomerID,
			expiresAt,
		)
		if err != nil {
			logging.Log.Channel("admin").Error(
				"Failed to insert discount: customerID=%d, productID=%d, error=%v",
				interest.CustomerID, interest.ProductID, err,
			)
			return fmt.Errorf("failed to create customer interest discount: %w", err)
		}
		logging.Log.Channel("admin").Info(
			"Created discount: customerID=%d, productID=%d, percentage=%.2f, expiresAt=%v",
			interest.CustomerID, interest.ProductID, discountPercentage, expiresAt,
		)
	}

	return tx.Commit()
}

// GeneratePurchaseFrequencyDiscounts creates discounts for frequently purchased products
func (s *ProductService) GeneratePurchaseFrequencyDiscounts() error {
	tx, err := s.db.Beginx()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	// Get customers with high purchase frequency for specific products
	query := `
		SELECT 
			cpf.customer_id,
			cpf.product_id,
			cpf.frequency_score,
			cpf.average_days_between_purchases,
			cpf.purchase_count
		FROM customer_purchase_frequency cpf
		INNER JOIN products p ON cpf.product_id = p.id
		WHERE cpf.frequency_rank_percentile >= 0.8 -- Top 20% frequency
		AND cpf.purchase_count >= 3 -- At least 3 purchases
		AND p.is_available = true
		AND NOT EXISTS (
			SELECT 1 FROM discounts d 
			WHERE d.customer_id = cpf.customer_id 
			AND d.product_id = cpf.product_id 
			AND d.discount_type = 'PURCHASE_FREQUENCY' 
			AND d.is_active = true
		)
		AND (cpf.last_purchase_at IS NULL OR cpf.last_purchase_at < CURRENT_DATE - INTERVAL '1 month')
		ORDER BY cpf.frequency_score DESC
		LIMIT 50
	`

	type frequencyData struct {
		CustomerID   int      `db:"customer_id"`
		ProductID    int      `db:"product_id"`
		Score        *float64 `db:"frequency_score"`
		AvgDays      *float64 `db:"average_days_between_purchases"`
		PurchaseCount int     `db:"purchase_count"`
	}

	var frequencies []frequencyData
	err = tx.Select(&frequencies, query)
	if err != nil {
		return fmt.Errorf("failed to get purchase frequencies: %w", err)
	}

	// Generate discounts based on frequency
	for _, freq := range frequencies {
		if freq.Score == nil || freq.AvgDays == nil {
			continue
		}

		// Higher frequency (lower avg days) = better discount
		discountPercentage := 5.0
		if *freq.AvgDays <= 30 {
			discountPercentage = 12.0 // Monthly repurchase
		} else if *freq.AvgDays <= 60 {
			discountPercentage = 8.0  // Bi-monthly
		} else if *freq.AvgDays <= 90 {
			discountPercentage = 6.0  // Quarterly
		}

		// Bonus for high purchase count
		if freq.PurchaseCount >= 10 {
			discountPercentage += 3.0
		} else if freq.PurchaseCount >= 5 {
			discountPercentage += 1.0
		}

		expiresAt := time.Now().AddDate(0, 0, 30) // 30 days to use

		insertQuery := `
			INSERT INTO discounts (
				discount_type, discount_percentage, product_id, customer_id, 
				is_active, starts_at, expires_at
			) VALUES ($1, $2, $3, $4, true, CURRENT_TIMESTAMP, $5)
		`

		_, err = tx.Exec(insertQuery, 
			models.DiscountTypePurchaseFrequency,
			discountPercentage,
			freq.ProductID,
			freq.CustomerID,
			expiresAt,
		)
		if err != nil {
			return fmt.Errorf("failed to create purchase frequency discount: %w", err)
		}
	}

	return tx.Commit()
}

// GenerateBundleDiscounts creates product bundles and associated discounts from basket affinity
func (s *ProductService) GenerateBundleDiscounts() error {
	tx, err := s.db.Beginx()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	// Get high-affinity product combinations
	query := `
		SELECT 
			ba.id,
			ba.product_ids,
			ba.support,
			ba.confidence,
			ba.lift
		FROM basket_affinity ba
		WHERE ba.confidence >= 0.6 -- At least 60% confidence
		AND ba.lift > 1.0 -- Positive association
		AND ba.support >= 0.05 -- At least 5% support
		AND NOT EXISTS (
			SELECT 1 FROM product_bundles pb 
			WHERE pb.affinity_rule_id = ba.id 
			AND pb.is_active = true
		)
		ORDER BY ba.lift DESC, ba.confidence DESC
		LIMIT 20
	`

	type affinityRule struct {
		ID         int     `db:"id"`
		ProductIDs models.JSONB `db:"product_ids"`
		Support    float64 `db:"support"`
		Confidence float64 `db:"confidence"`
		Lift       *float64 `db:"lift"`
	}

	var rules []affinityRule
	err = tx.Select(&rules, query)
	if err != nil {
		return fmt.Errorf("failed to get basket affinity rules: %w", err)
	}

	for _, rule := range rules {
		// Calculate discount percentage based on confidence and lift
		discountPercentage := 5.0 // Base discount
		if rule.Lift != nil {
			discountPercentage += (*rule.Lift - 1.0) * 10 // Add based on lift
		}
		discountPercentage += rule.Confidence * 15 // Add based on confidence

		// Cap at reasonable maximum
		if discountPercentage > 25.0 {
			discountPercentage = 25.0
		}

		expiresAt := time.Now().AddDate(0, 1, 0) // 1 month validity

		// Create product bundle
		bundleQuery := `
			INSERT INTO product_bundles (
				product_ids, affinity_rule_id, discount_percentage, 
				is_active, expires_at
			) VALUES ($1, $2, $3, true, $4)
			RETURNING id
		`

		var bundleID int
		err = tx.QueryRowx(bundleQuery, 
			rule.ProductIDs,
			rule.ID,
			discountPercentage,
			expiresAt,
		).Scan(&bundleID)
		if err != nil {
			return fmt.Errorf("failed to create product bundle: %w", err)
		}

		// Create associated discount
		discountQuery := `
			INSERT INTO discounts (
				discount_type, discount_percentage, bundle_id, product_ids,
				is_active, starts_at, expires_at
			) VALUES ($1, $2, $3, $4, true, CURRENT_TIMESTAMP, $5)
		`

		_, err = tx.Exec(discountQuery, 
			models.DiscountTypeBasketAffinity,
			discountPercentage,
			bundleID,
			rule.ProductIDs,
			expiresAt,
		)
		if err != nil {
			return fmt.Errorf("failed to create bundle discount: %w", err)
		}
	}

	return tx.Commit()
}

// GenerateSaleVelocityDiscounts creates discounts for products predicted to sell well
func (s *ProductService) GenerateFastVelocityDiscounts() error {
	tx, err := s.db.Beginx()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	// Get products with high predicted sales velocity
	query := `
		SELECT 
			ap.product_id,
			ap.predicted_sales_velocity_value,
			pm.sales_velocity_30d,
			s.quantity
		FROM arima_predictions ap
		INNER JOIN product_metrics pm ON ap.product_id = pm.product_id
		INNER JOIN stocks s ON ap.product_id = s.product_id
		INNER JOIN products p ON ap.product_id = p.id
		WHERE ap.prediction_date = CURRENT_DATE
		AND ap.predicted_sales_velocity_value > pm.sales_velocity_30d * 1.5 -- 50% increase predicted
		AND s.quantity > 10 -- Sufficient stock
		AND p.is_available = true
		AND NOT EXISTS (
			SELECT 1 FROM discounts d 
			WHERE d.product_id = ap.product_id 
			AND d.discount_type = 'FAST_VELOCITY' 
			AND d.is_active = true
		)
		ORDER BY ap.predicted_sales_velocity_value DESC
		LIMIT 15
	`

	type velocityData struct {
		ProductID        int     `db:"product_id"`
		PredictedVelocity float64 `db:"predicted_sales_velocity_value"`
		CurrentVelocity  float64 `db:"sales_velocity_30d"`
		Stock            int     `db:"quantity"`
	}

	var velocities []velocityData
	err = tx.Select(&velocities, query)
	if err != nil {
		return fmt.Errorf("failed to get velocity predictions: %w", err)
	}

	for _, vel := range velocities {
		// Calculate discount based on velocity increase ratio
		velocityRatio := vel.PredictedVelocity / math.Max(vel.CurrentVelocity, 1)
		discountPercentage := 3.0 + (velocityRatio-1.0)*8 // Base 3% + ratio-based

		// Cap discount
		if discountPercentage > 15.0 {
			discountPercentage = 15.0
		}

		expiresAt := time.Now().AddDate(0, 0, 14) // 2 weeks to capitalize on velocity

		insertQuery := `
			INSERT INTO discounts (
				discount_type, discount_percentage, product_id, 
				is_active, starts_at, expires_at
			) VALUES ($1, $2, $3, true, CURRENT_TIMESTAMP, $4)
		`

		_, err = tx.Exec(insertQuery, 
			models.DiscountTypeFastVelocity,
			discountPercentage,
			vel.ProductID,
			expiresAt,
		)
		if err != nil {
			return fmt.Errorf("failed to create fast velocity discount: %w", err)
		}
	}

	return tx.Commit()
}

// GenerateClearanceDiscounts creates discounts for products predicted to run low on stock
func (s *ProductService) GenerateClearanceDiscounts() error {
	tx, err := s.db.Beginx()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	// Get products with predicted low stock or already low stock
	query := `
		SELECT DISTINCT
			p.id as product_id,
			s.quantity,
			COALESCE(ap.predicted_low_stock_value, s.quantity) as predicted_stock,
			pm.sales_velocity_7d
		FROM products p
		INNER JOIN stocks s ON p.id = s.product_id
		INNER JOIN product_metrics pm ON p.id = pm.product_id
		LEFT JOIN arima_predictions ap ON p.id = ap.product_id AND ap.prediction_date = CURRENT_DATE
		WHERE (
			s.quantity <= 20 OR -- Currently low stock
			(ap.predicted_low_stock_value IS NOT NULL AND ap.predicted_low_stock_value <= 15) -- Predicted low stock
		)
		AND p.is_available = true
		AND s.quantity > 0 -- Still have some stock
		AND NOT EXISTS (
			SELECT 1 FROM discounts d 
			WHERE d.product_id = p.id 
			AND d.discount_type = 'CLEARANCE' 
			AND d.is_active = true
		)
		ORDER BY s.quantity ASC, ap.predicted_low_stock_value ASC NULLS LAST
		LIMIT 25
	`

	type stockData struct {
		ProductID      int     `db:"product_id"`
		CurrentStock   int     `db:"quantity"`
		PredictedStock float64 `db:"predicted_stock"`
		Velocity       float64 `db:"sales_velocity_7d"`
	}

	var stocks []stockData
	err = tx.Select(&stocks, query)
	if err != nil {
		return fmt.Errorf("failed to get low stock predictions: %w", err)
	}

	for _, stock := range stocks {
		// Calculate discount based on urgency
		var discountPercentage float64
		
		minStock := math.Min(float64(stock.CurrentStock), stock.PredictedStock)
		
		if minStock <= 5 {
			discountPercentage = 30.0 // Very urgent
		} else if minStock <= 10 {
			discountPercentage = 20.0 // Urgent
		} else if minStock <= 15 {
			discountPercentage = 15.0 // Moderate
		} else {
			discountPercentage = 10.0 // Preventive
		}

		// Adjust based on sales velocity
		if stock.Velocity > 5 {
			discountPercentage += 5.0 // Fast-moving items get extra discount
		}

		// Cap at 40%
		if discountPercentage > 40.0 {
			discountPercentage = 40.0
		}

		// Longer expiry for clearance items
		expiresAt := time.Now().AddDate(0, 0, 21) // 3 weeks

		insertQuery := `
			INSERT INTO discounts (
				discount_type, discount_percentage, product_id, 
				is_active, starts_at, expires_at
			) VALUES ($1, $2, $3, true, CURRENT_TIMESTAMP, $4)
		`

		_, err = tx.Exec(insertQuery, 
			models.DiscountTypeClearance,
			discountPercentage,
			stock.ProductID,
			expiresAt,
		)
		if err != nil {
			return fmt.Errorf("failed to create clearance discount: %w", err)
		}
	}

	return tx.Commit()
}

// =============================================================================
// MOCK DISCOUNT GENERATION
// Lacking good seed data
// =============================================================================

// MockGenerateCustomerInterestDiscounts creates mock discounts for customers based on simulated interest rankings
func (s *ProductService) MockGenerateCustomerInterestDiscounts() error {
	logging.Log.Channel("admin").Info("MockGenerateCustomerInterestDiscounts started")

	tx, err := s.db.Beginx()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	// Get valid product and customer IDs from database
	productIDs, err := s.getValidProductIDs(tx, 100) // Get more than we need
	if err != nil {
		return err
	}
	if len(productIDs) == 0 {
		return fmt.Errorf("no products found in database")
	}

	customerIDs, err := s.getValidCustomerIDs(tx, 100) // Get more than we need
	if err != nil {
		return err
	}
	if len(customerIDs) == 0 {
		return fmt.Errorf("no customers found in database")
	}

	// Simulate 50 customer-product pairs with mock interest data
	type mockInterest struct {
		CustomerID int
		ProductID  int
		Tier       string
		Score      float64
	}

	var mockInterests []mockInterest
	for i := 0; i < 50; i++ {
		tier := "medium"
		if rand.Float64() > 0.7 { // 30% chance for high tier
			tier = "high"
		}
		mockInterests = append(mockInterests, mockInterest{
			CustomerID: customerIDs[rand.Intn(len(customerIDs))], // Use valid customer ID
			ProductID:  productIDs[rand.Intn(len(productIDs))],   // Use valid product ID
			Tier:       tier,
			Score:      50.0 + rand.Float64()*50, // Score between 50-100
		})
	}

	logging.Log.Channel("admin").Info("Generated %d mock customer interest records", len(mockInterests))

	// Generate discounts based on mock interest tier
	for _, interest := range mockInterests {
		logging.Log.Channel("admin").Debug(
			"Processing mock interest: customerID=%d, productID=%d, tier=%s, score=%.2f",
			interest.CustomerID, interest.ProductID, interest.Tier, interest.Score,
		)

		var discountPercentage float64
		var expiresAt time.Time

		switch interest.Tier {
		case "high":
			discountPercentage = 15.0 + (interest.Score/100)*5 // 15-20% based on score
			expiresAt = time.Now().AddDate(0, 0, 7)           // 7 days
		case "medium":
			discountPercentage = 8.0 + (interest.Score/100)*4 // 8-12% based on score
			expiresAt = time.Now().AddDate(0, 0, 14)         // 14 days
		default:
			continue
		}

		insertQuery := `
			INSERT INTO discounts (
				discount_type, discount_percentage, product_id, customer_id, 
				is_active, starts_at, expires_at
			) VALUES ($1, $2, $3, $4, true, CURRENT_TIMESTAMP, $5)
		`

		_, err = tx.Exec(insertQuery,
			models.DiscountTypeCustomerRanking,
			discountPercentage,
			interest.ProductID,
			interest.CustomerID,
			expiresAt,
		)
		if err != nil {
			logging.Log.Channel("admin").Error(
				"Failed to insert mock discount: customerID=%d, productID=%d, error=%v",
				interest.CustomerID, interest.ProductID, err,
			)
			return fmt.Errorf("failed to create mock customer interest discount: %w", err)
		}
		logging.Log.Channel("admin").Info(
			"Created mock discount: customerID=%d, productID=%d, percentage=%.2f, expiresAt=%v",
			interest.CustomerID, interest.ProductID, discountPercentage, expiresAt,
		)
	}

	return tx.Commit()
}

// MockGeneratePurchaseFrequencyDiscounts creates mock discounts for frequently purchased products
func (s *ProductService) MockGeneratePurchaseFrequencyDiscounts() error {
	logging.Log.Channel("admin").Info("MockGeneratePurchaseFrequencyDiscounts started")

	tx, err := s.db.Beginx()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	// Get valid product and customer IDs
	productIDs, err := s.getValidProductIDs(tx, 50)
	if err != nil {
		return err
	}
	if len(productIDs) == 0 {
		return fmt.Errorf("no products found in database")
	}

	customerIDs, err := s.getValidCustomerIDs(tx, 50)
	if err != nil {
		return err
	}
	if len(customerIDs) == 0 {
		return fmt.Errorf("no customers found in database")
	}

	// Simulate 30 customer-product pairs with mock frequency data
	type mockFrequency struct {
		CustomerID   int
		ProductID    int
		Score        float64
		AvgDays      float64
		PurchaseCount int
	}

	var mockFrequencies []mockFrequency
	for i := 0; i < 30; i++ {
		mockFrequencies = append(mockFrequencies, mockFrequency{
			CustomerID:    customerIDs[rand.Intn(len(customerIDs))], // Use valid customer ID
			ProductID:     productIDs[rand.Intn(len(productIDs))],   // Use valid product ID
			Score:         0.8 + rand.Float64()*0.2, // Score between 0.8-1.0
			AvgDays:       20 + rand.Float64()*70,   // Days between 20-90
			PurchaseCount: 3 + rand.Intn(8),         // 3-10 purchases
		})
	}

	logging.Log.Channel("admin").Info("Generated %d mock purchase frequency records", len(mockFrequencies))

	// Generate discounts based on mock frequency
	for _, freq := range mockFrequencies {
		discountPercentage := 5.0
		if freq.AvgDays <= 30 {
			discountPercentage = 12.0 // Monthly repurchase
		} else if freq.AvgDays <= 60 {
			discountPercentage = 8.0 // Bi-monthly
		} else if freq.AvgDays <= 90 {
			discountPercentage = 6.0 // Quarterly
		}

		// Bonus for high purchase count
		if freq.PurchaseCount >= 10 {
			discountPercentage += 3.0
		} else if freq.PurchaseCount >= 5 {
			discountPercentage += 1.0
		}

		expiresAt := time.Now().AddDate(0, 0, 30) // 30 days to use

		insertQuery := `
			INSERT INTO discounts (
				discount_type, discount_percentage, product_id, customer_id, 
				is_active, starts_at, expires_at
			) VALUES ($1, $2, $3, $4, true, CURRENT_TIMESTAMP, $5)
		`

		_, err = tx.Exec(insertQuery,
			models.DiscountTypePurchaseFrequency,
			discountPercentage,
			freq.ProductID,
			freq.CustomerID,
			expiresAt,
		)
		if err != nil {
			logging.Log.Channel("admin").Error(
				"Failed to insert mock discount: customerID=%d, productID=%d, error=%v",
				freq.CustomerID, freq.ProductID, err,
			)
			return fmt.Errorf("failed to create mock purchase frequency discount: %w", err)
		}
	}

	return tx.Commit()
}

// MockGenerateBundleDiscounts creates mock product bundles and associated discounts
func (s *ProductService) MockGenerateBundleDiscounts() error {
	logging.Log.Channel("admin").Info("MockGenerateBundleDiscounts started")

	tx, err := s.db.Beginx()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	// Get valid product IDs
	productIDs, err := s.getValidProductIDs(tx, 100)
	if err != nil {
		return err
	}
	if len(productIDs) < 3 {
		return fmt.Errorf("need at least 3 products in database for bundles")
	}

	// Simulate 20 product bundle rules
	type mockAffinityRule struct {
		ID         int
		ProductIDs []int
		Support    float64
		Confidence float64
		Lift       float64
	}

	var mockRules []mockAffinityRule
	for i := 0; i < 20; i++ {
		// Generate 2-3 product IDs per bundle using valid IDs
		numProducts := 2 + rand.Intn(2)
		ruleProductIDs := make([]int, numProducts)

		// Ensure unique product IDs in bundle
		usedIndices := make(map[int]bool)
		for j := 0; j < numProducts; j++ {
			var idx int
			for {
				idx = rand.Intn(len(productIDs))
				if !usedIndices[idx] {
					break
				}
			}
			usedIndices[idx] = true
			ruleProductIDs[j] = productIDs[idx]
		}

		mockRules = append(mockRules, mockAffinityRule{
			ID:         i + 1,
			ProductIDs: ruleProductIDs,
			Support:    0.05 + rand.Float64()*0.15, // 5-20% support
			Confidence: 0.6 + rand.Float64()*0.3,   // 60-90% confidence
			Lift:       1.0 + rand.Float64()*2,     // 1.0-3.0 lift
		})
	}

	for _, rule := range mockRules {
		discountPercentage := 5.0 // Base discount
		discountPercentage += (rule.Lift - 1.0) * 10
		discountPercentage += rule.Confidence * 15
		if discountPercentage > 25.0 {
			discountPercentage = 25.0
		}

		expiresAt := time.Now().AddDate(0, 1, 0) // 1 month validity

		// Convert product IDs to JSONB
		productIDsJSON, err := json.Marshal(rule.ProductIDs)
		if err != nil {
			logging.Log.Channel("admin").Error("Failed to marshal product IDs: %v", err)
			return fmt.Errorf("failed to marshal product IDs: %w", err)
		}

		bundleQuery := `
			INSERT INTO product_bundles (
				product_ids, affinity_rule_id, discount_percentage, 
				is_active, expires_at
			) VALUES ($1, $2, $3, true, $4)
			RETURNING id
		`

		var bundleID int
		err = tx.QueryRowx(bundleQuery,
			productIDsJSON,
			rule.ID,
			discountPercentage,
			expiresAt,
		).Scan(&bundleID)
		if err != nil {
			logging.Log.Channel("admin").Error("Failed to create mock bundle: %v", err)
			return fmt.Errorf("failed to create mock product bundle: %w", err)
		}

		discountQuery := `
			INSERT INTO discounts (
				discount_type, discount_percentage, bundle_id, product_ids,
				is_active, starts_at, expires_at
			) VALUES ($1, $2, $3, $4, true, CURRENT_TIMESTAMP, $5)
		`

		_, err = tx.Exec(discountQuery,
			models.DiscountTypeBasketAffinity,
			discountPercentage,
			bundleID,
			productIDsJSON,
			expiresAt,
		)
		if err != nil {
			logging.Log.Channel("admin").Error("Failed to create mock bundle discount: %v", err)
			return fmt.Errorf("failed to create mock bundle discount: %w", err)
		}
	}

	return tx.Commit()
}

// MockGenerateFastVelocityDiscounts creates mock discounts for products predicted to sell well
func (s *ProductService) MockGenerateFastVelocityDiscounts() error {
	logging.Log.Channel("admin").Info("MockGenerateFastVelocityDiscounts started")

	tx, err := s.db.Beginx()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	// Get valid product IDs
	productIDs, err := s.getValidProductIDs(tx, 20)
	if err != nil {
		return err
	}
	if len(productIDs) == 0 {
		return fmt.Errorf("no products found in database")
	}

	// Simulate 15 products with high predicted velocity
	type mockVelocity struct {
		ProductID        int
		PredictedVelocity float64
		CurrentVelocity  float64
		Stock            int
	}

	numVelocities := 15
	if len(productIDs) < numVelocities {
		numVelocities = len(productIDs)
	}

	var mockVelocities []mockVelocity
	for i := 0; i < numVelocities; i++ {
		currentVel := 10.0 + rand.Float64()*20 // 10-30 units
		mockVelocities = append(mockVelocities, mockVelocity{
			ProductID:        productIDs[i], // Use valid product ID
			PredictedVelocity: currentVel * (1.5 + rand.Float64()*0.5), // 50-100% increase
			CurrentVelocity:  currentVel,
			Stock:            20 + rand.Intn(80), // 20-100 units
		})
	}

	for _, vel := range mockVelocities {
		velocityRatio := vel.PredictedVelocity / math.Max(vel.CurrentVelocity, 1)
		discountPercentage := 3.0 + (velocityRatio-1.0)*8
		if discountPercentage > 15.0 {
			discountPercentage = 15.0
		}

		expiresAt := time.Now().AddDate(0, 0, 14) // 2 weeks

		insertQuery := `
			INSERT INTO discounts (
				discount_type, discount_percentage, product_id, 
				is_active, starts_at, expires_at
			) VALUES ($1, $2, $3, true, CURRENT_TIMESTAMP, $4)
		`

		_, err = tx.Exec(insertQuery,
			models.DiscountTypeFastVelocity,
			discountPercentage,
			vel.ProductID,
			expiresAt,
		)
		if err != nil {
			logging.Log.Channel("admin").Error("Failed to create mock velocity discount: %v", err)
			return fmt.Errorf("failed to create mock fast velocity discount: %w", err)
		}
	}

	return tx.Commit()
}

// MockGenerateClearanceDiscounts creates mock discounts for products predicted to run low on stock
func (s *ProductService) MockGenerateClearanceDiscounts() error {
	logging.Log.Channel("admin").Info("MockGenerateClearanceDiscounts started")

	tx, err := s.db.Beginx()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	// Get valid product IDs
	productIDs, err := s.getValidProductIDs(tx, 30)
	if err != nil {
		return err
	}
	if len(productIDs) == 0 {
		return fmt.Errorf("no products found in database")
	}

	// Simulate 25 products with low stock
	type mockStock struct {
		ProductID      int
		CurrentStock   int
		PredictedStock float64
		Velocity       float64
	}

	numStocks := 25
	if len(productIDs) < numStocks {
		numStocks = len(productIDs)
	}

	var mockStocks []mockStock
	for i := 0; i < numStocks; i++ {
		currentStock := 5 + rand.Intn(16) // 5-20 units
		mockStocks = append(mockStocks, mockStock{
			ProductID:      productIDs[i], // Use valid product ID
			CurrentStock:   currentStock,
			PredictedStock: float64(currentStock) * (0.5 + rand.Float64()*0.5), // 50-100% of current
			Velocity:       2.0 + rand.Float64()*8, // 2-10 units/week
		})
	}

	for _, stock := range mockStocks {
		var discountPercentage float64
		minStock := math.Min(float64(stock.CurrentStock), stock.PredictedStock)

		if minStock <= 5 {
			discountPercentage = 30.0
		} else if minStock <= 10 {
			discountPercentage = 20.0
		} else if minStock <= 15 {
			discountPercentage = 15.0
		} else {
			discountPercentage = 10.0
		}

		if stock.Velocity > 5 {
			discountPercentage += 5.0
		}

		if discountPercentage > 40.0 {
			discountPercentage = 40.0
		}

		expiresAt := time.Now().AddDate(0, 0, 21) // 3 weeks

		insertQuery := `
			INSERT INTO discounts (
				discount_type, discount_percentage, product_id, 
				is_active, starts_at, expires_at
			) VALUES ($1, $2, $3, true, CURRENT_TIMESTAMP, $4)
		`

		_, err = tx.Exec(insertQuery,
			models.DiscountTypeClearance,
			discountPercentage,
			stock.ProductID,
			expiresAt,
		)
		if err != nil {
			logging.Log.Channel("admin").Error("Failed to create mock clearance discount: %v", err)
			return fmt.Errorf("failed to create mock clearance discount: %w", err)
		}
	}

	return tx.Commit()
}

// Additional helper function to check if tables exist and have data
func (s *ProductService) ValidateMockDataRequirements(tx *sqlx.Tx) error {
	// Check products table
	var productCount int
	err := tx.QueryRow("SELECT COUNT(*) FROM products").Scan(&productCount)
	if err != nil {
		return fmt.Errorf("failed to count products: %w", err)
	}
	if productCount == 0 {
		return fmt.Errorf("products table is empty - cannot generate mock discounts")
	}

	// Check customers table
	var customerCount int
	err = tx.QueryRow("SELECT COUNT(*) FROM customers").Scan(&customerCount)
	if err != nil {
		return fmt.Errorf("failed to count customers: %w", err)
	}
	if customerCount == 0 {
		return fmt.Errorf("customers table is empty - cannot generate mock discounts")
	}

	logging.Log.Channel("admin").Info("Validation passed: %d products, %d customers", productCount, customerCount)
	return nil
}

// Helper function to get valid product IDs from database
func (s *ProductService) getValidProductIDs(tx *sqlx.Tx, limit int) ([]int, error) {
	var productIDs []int
	query := "SELECT id FROM products ORDER BY RANDOM() LIMIT $1"
	err := tx.Select(&productIDs, query, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch valid product IDs: %w", err)
	}
	return productIDs, nil
}

// Helper function to get valid customer IDs from database
func (s *ProductService) getValidCustomerIDs(tx *sqlx.Tx, limit int) ([]int, error) {
	var customerIDs []int
	query := "SELECT id FROM customers ORDER BY RANDOM() LIMIT $1"
	err := tx.Select(&customerIDs, query, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch valid customer IDs: %w", err)
	}
	return customerIDs, nil
}

// =============================================================================
// SINGLE PRODUCT
// Display Product Details, Reviews, 
// Display Customers ranked in terms of interest and purchase frequency
// Display it's available discounts, if it's in a bundle and ARIMA?
// =============================================================================

// TODO: 	Get Reviews, 
// 			Get Purchase Frequency Rankings, 
// 			Get Interest Rankings, 
// 			Get Price Recommendations
//        	Get Basket Affinity
// 			Get Discounts for that product
// 			Get ARIMA

func (s *ProductService) CreateProduct(categoryID int, brandID int, name string, description string, imageURL string, quantity int) error {
	tx, err := s.db.Beginx()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	productQuery := `
		INSERT INTO products (category_id, brand_id, name, description)
		VALUES ($1, $2, $3, $4)
		RETURNING id
	`

	var productID int
	err = tx.QueryRowx(productQuery, categoryID, brandID, name, description).Scan(&productID)
	if err != nil {
		return fmt.Errorf("failed to insert product: %w", err)
	}

	imageQuery := `
		INSERT INTO product_images (product_id, image_url)
		VALUES ($1, $2)
	`
	_, err = tx.Exec(imageQuery, productID, imageURL)
	if err != nil {
		return fmt.Errorf("failed to insert product image: %w", err)
	}

	pricingQuery := `
		INSERT INTO product_pricing (product_id)
		VALUES ($1)
	`
	_, err = tx.Exec(pricingQuery, productID)
	if err != nil {
		return fmt.Errorf("failed to insert product pricing: %w", err)
	}

	stockQuery := `
		INSERT INTO stocks (product_id, quantity, last_restocked_at)
		VALUES ($1, $2, $3)
	`
	_, err = tx.Exec(stockQuery, productID, quantity, time.Now())
	if err != nil {
		return fmt.Errorf("failed to insert stock: %w", err)
	}

	metricsQuery := `
		INSERT INTO product_metrics (product_id, average_rating, review_count, total_sales_count, total_revenue, sales_velocity_30d)
		VALUES($1, 0, 0, 0, 0, 0)
	`
	_, err = tx.Exec(metricsQuery, productID)
	if err != nil {
		return fmt.Errorf("failed to insert product metrics: %w", err)
	}

	return tx.Commit()
}

func (s *ProductService) GetProductDetails(productID int) (*models.DashboardProductDetails, error) {
	query := `
		SELECT 
			p.id, p.category_id, p.brand_id, p.name, p.description, p.is_available, p.created_at, p.updated_at,
			c.name as category_name,
			b.name as brand_name,
			pi.image_url,
			pp.base_price,
			s.quantity, s.last_restocked_at,
			pm.average_rating, pm.review_count, pm.total_sales_count, pm.total_revenue, pm.sales_velocity_30d, pm.category_rank
		FROM products p
		LEFT JOIN categories c ON p.category_id = c.id
		LEFT JOIN brands b ON p.brand_id = b.id
		LEFT JOIN product_images pi ON p.id = pi.product_id
		LEFT JOIN product_pricing pp ON p.id = pp.product_id
		LEFT JOIN stocks s ON p.id = s.product_id
		LEFT JOIN product_metrics pm ON p.id = pm.product_id
		WHERE p.id = $1
	`

	var details models.DashboardProductDetails
	err := s.db.Get(&details, query, productID)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("product with id %d not found", productID)
		}
		return nil, fmt.Errorf("failed to get product details: %w", err)
	}

	return &details, nil
}

// GetProductInterestRankings returns customers ranked by their interest in a product
func (s *ProductService) GetProductInterestRankings(productID int, limit int) ([]models.CustomerRanking, error) {
	query := `
		SELECT 
			cr.id, cr.customer_id, cr.product_id,
			cr.wishlist_duration_days, cr.wishlist_views, cr.wishlist_score, cr.wishlist_rank,
			cr.search_frequency, cr.search_recency, cr.search_score, cr.search_rank,
			cr.total_time_spent, cr.page_view_count, cr.time_score, cr.time_rank,
			cr.composite_interest_score, cr.interest_percentile, cr.discount_tier,
			cr.last_calculated
		FROM customer_rankings cr
		WHERE cr.product_id = $1
		ORDER BY cr.composite_interest_score DESC
		LIMIT $2
	`

	var rankings []models.CustomerRanking
	err := s.db.Select(&rankings, query, productID, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get product interest rankings: %w", err)
	}

	return rankings, nil
}

// GetProductPurchaseFrequencies returns customers with purchase frequency data for a product
func (s *ProductService) GetProductPurchaseFrequencies(productID int, limit int) ([]models.CustomerPurchaseFrequency, error) {
	query := `
		SELECT 
			cpf.id, cpf.customer_id, cpf.product_id, cpf.purchase_count,
			cpf.first_purchase_at, cpf.last_purchase_at, cpf.average_days_between_purchases,
			cpf.frequency_score, cpf.frequency_rank, cpf.frequency_rank_percentile,
			cpf.updated_at
		FROM customer_purchase_frequency cpf
		WHERE cpf.product_id = $1
		ORDER BY cpf.frequency_score DESC NULLS LAST
		LIMIT $2
	`

	var frequencies []models.CustomerPurchaseFrequency
	err := s.db.Select(&frequencies, query, productID, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get product purchase frequencies: %w", err)
	}

	return frequencies, nil
}

// GetProductBasketAffinities returns basket affinity rules that include the product
func (s *ProductService) GetProductBasketAffinities(productID int) ([]models.BasketAffinity, error) {
	query := `
		SELECT 
			ba.id, ba.product_ids, ba.support, ba.confidence, ba.lift,
			ba.transaction_count, ba.last_calculated, ba.created_at
		FROM basket_affinity ba
		WHERE ba.product_ids @> $1
		ORDER BY ba.lift DESC NULLS LAST, ba.confidence DESC
		LIMIT 10
	`

	// Create JSON array with single product ID
	productArray := fmt.Sprintf("[%d]", productID)

	var affinities []models.BasketAffinity
	err := s.db.Select(&affinities, query, productArray)
	if err != nil {
		return nil, fmt.Errorf("failed to get product basket affinities: %w", err)
	}

	return affinities, nil
}

// GetProductDiscounts returns all active discounts for a product
func (s *ProductService) GetProductDiscounts(productID int) ([]models.Discount, error) {
	query := `
		SELECT 
			d.id, d.discount_type, d.discount_percentage, d.product_id, d.customer_id,
			d.bundle_id, d.product_ids, d.is_active, d.starts_at, d.expires_at,
			d.created_at, d.updated_at
		FROM discounts d
		WHERE (d.product_id = $1 OR d.product_ids @> $2)
		AND d.is_active = true
		AND (d.expires_at IS NULL OR d.expires_at > CURRENT_TIMESTAMP)
		ORDER BY d.discount_percentage DESC, d.created_at DESC
	`

	productArray := fmt.Sprintf("[%d]", productID)

	var discounts []models.Discount
	err := s.db.Select(&discounts, query, productID, productArray)
	if err != nil {
		return nil, fmt.Errorf("failed to get product discounts: %w", err)
	}

	return discounts, nil
}

func (s *ProductService) GetProductImagePath(productID int) (string, error) {
	var imageURL string
	query := `
		SELECT image_url
		FROM product_images
		WHERE product_id = $1
	`
	err := s.db.Get(&imageURL, query, productID)
	if err != nil {
		if err == sql.ErrNoRows {
			return "", fmt.Errorf("image not found for product %d", productID)
		}
		return "", fmt.Errorf("failed to get product image: %w", err)
	}
	return imageURL, nil
}

func (s *ProductService) UpdateProductDetails(productID int, updates models.Product) error {
	query := `
		UPDATE products 
		SET name = $1,
			description = $2,
			category_id = $3,
			brand_id = $4,
			updated_at = CURRENT_TIMESTAMP
		WHERE id = $5
	`
	result, err := s.db.Exec(query,
		updates.Name,
		updates.Description,
		updates.CategoryID,
		updates.BrandID,
		productID,
	)
	if err != nil {
		return fmt.Errorf("failed to update product details: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("product with id %d not found", productID)
	}

	return nil
}

// python script has crawled serp and can now get price recommendations, might need to get serp data too
func (s *ProductService) GetPriceRecommendations(productID int) ([]models.PriceRecommendationDetail, error) {
	logging.Log.Channel("admin").Info("get recommendations called")
	// Get all price recommendations for the product
	priceQuery := `
		SELECT 
			id, product_id, median_price, min_price, max_price, weighted_average, price_count, average_confidence, high_confidence_count, calculation_method, created_at
		FROM price_recommendations
		WHERE product_id = $1
		ORDER BY created_at DESC
	`
	var recommendations []models.PriceRecommendationDetail
	err := s.db.Select(&recommendations, priceQuery, productID)
	if err != nil {
		logging.Log.Channel("admin").Error("failed to get price recommendations: %v", err)
		return nil, fmt.Errorf("failed to get price recommendations: %w", err)
	}

	serpQuery := `
		SELECT 
			id, product_id, price_recommendation_id, title, snippet, link, source, extracted_price, price_confidence, search_query, scraped_at
		FROM serp_results
		WHERE price_recommendation_id = $1
		ORDER BY scraped_at DESC
	`

	for i := range recommendations {
		var serpResults []models.SERPResult
		err := s.db.Select(&serpResults, serpQuery, recommendations[i].ID)
		if err != nil {
			logging.Log.Channel("admin").Error("failed to get serp")
			return nil, fmt.Errorf("failed to get SERP results for recommendation %d: %w", recommendations[i].ID, err)
		}
		recommendations[i].SERPResults = serpResults
	}

	logging.Log.Channel("admin").Info("Recommendations sent: %v", recommendations)
	return recommendations, nil
}

func (s *ProductService) UpdateProductPricing(productID int, pricing models.ProductPricing) error {
	query := `
		UPDATE product_pricing 
		SET base_price = $1,
			updated_at = CURRENT_TIMESTAMP
		WHERE product_id = $2
	`

	result, err := s.db.Exec(query,
		pricing.BasePrice,
		productID,
	)
	if err != nil {
		return fmt.Errorf("failed to update product pricing: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("product pricing not found for product %d", productID)
	}

	return nil
}

func (s *ProductService) UpdateProductImagePath(productID int, newImageURL string) error {
	query := `
		UPDATE product_images
		SET image_url = $1, updated_at = CURRENT_TIMESTAMP
		WHERE product_id = $2
	`
	result, err := s.db.Exec(query, newImageURL, productID)
	if err != nil {
		return fmt.Errorf("failed to update product image: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("product image not found for product %d", productID)
	}

	return nil
}

func (s *ProductService) Restock(productID int, quantity int) error {
	tx, err := s.db.Beginx()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	// Update stock quantity
	updateQuery := `
		UPDATE stocks
		SET quantity = quantity + $1, 
			last_restocked_at = CURRENT_TIMESTAMP, 
			updated_at = CURRENT_TIMESTAMP
		WHERE product_id = $2
		RETURNING quantity
	`
	var newQuantity int
	err = tx.QueryRowx(updateQuery, quantity, productID).Scan(&newQuantity)
	if err != nil {
		return fmt.Errorf("failed to update stock: %w", err)
	}

	// Record the stock change (positive for restock)
	incrementQuery := `
		INSERT INTO stock_changes (product_id, action, quantity_change, quantity_after)
		VALUES ($1, 'increment', $2, $3)
	`
	_, err = tx.Exec(incrementQuery, productID, quantity, newQuantity)
	if err != nil {
		return fmt.Errorf("failed to record stock change: %w", err)
	}

	return tx.Commit()
}

func (s *ProductService) MarkProductAvailableForPurchase(productID int) error {
	// Check if product has base price and stock > 0
	checkQuery := `
		SELECT pp.base_price, s.quantity
		FROM products p
		LEFT JOIN product_pricing pp ON p.id = pp.product_id
		LEFT JOIN stocks s ON p.id = s.product_id
		WHERE p.id = $1
	`

	var basePrice sql.NullFloat64
	var quantity sql.NullInt32

	err := s.db.QueryRow(checkQuery, productID).Scan(&basePrice, &quantity)
	if err != nil {
		if err == sql.ErrNoRows {
			return fmt.Errorf("product with id %d not found", productID)
		}
		return fmt.Errorf("failed to check product availability requirements: %w", err)
	}

	// Validate requirements
	if !basePrice.Valid || basePrice.Float64 <= 0 {
		return fmt.Errorf("product %d cannot be marked available: no base price set", productID)
	}

	if !quantity.Valid || quantity.Int32 <= 0 {
		return fmt.Errorf("product %d cannot be marked available: no stock available", productID)
	}

	// Mark as available
	updateQuery := `
		UPDATE products 
		SET is_available = true, updated_at = CURRENT_TIMESTAMP
		WHERE id = $1
	`

	result, err := s.db.Exec(updateQuery, productID)
	if err != nil {
		return fmt.Errorf("failed to mark product as available: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("product with id %d not found", productID)
	}

	return nil
}

func (s *ProductService) GetProductReviews(productID int) ([]models.Review, error) {
	query := `
		SELECT r.id, r.customer_id, r.product_id, r.rating, r.comment, r.created_at, r.updated_at
		FROM reviews r
		WHERE r.product_id = $1
		ORDER BY r.created_at DESC
	`

	var reviews []models.Review
	err := s.db.Select(&reviews, query, productID)
	if err != nil {
		return nil, fmt.Errorf("failed to get product reviews: %w", err)
	}

	return reviews, nil
}

func (s *ProductService) GetProductSales(productID int) ([]models.Sale, error) {
	query := `
		SELECT 
			s.id, s.order_id, s.product_id, s.sale_type, s.quantity, 
			s.unit_price, s.discount_applied, s.discount_amount, 
			s.final_unit_price, s.line_total, s.discount_data, s.created_at
		FROM sales s
		WHERE s.product_id = $1
		ORDER BY s.created_at DESC
	`

	var sales []models.Sale
	err := s.db.Select(&sales, query, productID)
	if err != nil {
		return nil, fmt.Errorf("failed to get product sales: %w", err)
	}

	return sales, nil
}
