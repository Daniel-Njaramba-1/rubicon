package customersvc

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"math"
	"rubicon/models"
	"strings"

	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
)

type ProductService struct {
	db *sqlx.DB
}

func NewProductService (db *sqlx.DB) *ProductService {
	return &ProductService{db: db}
}

// for simplicity assume customer is always authenticated
func (s *ProductService) GetProductCards(customerID int, pageID int, perPage int, category string, brand string, search string, discounted bool, inBundle bool) (*models.ShopProductPage, error) {
	offset := (pageID - 1) * perPage

	// Record search query if provided and return search ID
	var searchID *int
	if search != "" {
		id, err := s.RecordSearchQuery(customerID, search)
		if err != nil {
			// Log error but don't fail the entire request
			fmt.Printf("Warning: failed to record search query: %v\n", err)
		} else {
			searchID = &id
		}
	}

	// Build WHERE clause with filters
	whereConditions := []string{"where p.is_available = TRUE"}
	args := []interface{}{}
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

	// Add customer ID as the first parameter for discount filtering
	customerIDArg := customerID
	countArgs := append([]interface{}{customerIDArg}, args...)
	dataArgs := append([]interface{}{customerID}, args...)

	if discounted {
		whereConditions = append(whereConditions, "best_discount.id IS NOT NULL")
	}

	if inBundle {
		whereConditions = append(whereConditions, "bundle_info.bundle_id IS NOT NULL")
	}

	whereClause := strings.Join(whereConditions, " AND ")

	// Enhanced query with proper discount selection (best discount per product)
	baseQuery := `
		FROM products p
		LEFT JOIN categories c ON p.category_id = c.id
		LEFT JOIN brands b ON p.brand_id = b.id
		LEFT JOIN product_images pi ON p.id = pi.product_id
		LEFT JOIN product_pricing pp ON p.id = pp.product_id
		LEFT JOIN stocks s ON p.id = s.product_id
		LEFT JOIN product_metrics pm ON p.id = pm.product_id
		LEFT JOIN LATERAL (
			SELECT d.id, d.discount_type, d.discount_percentage, d.expires_at
			FROM discounts d
			WHERE d.product_id = p.id
				AND (d.customer_id IS NULL OR d.customer_id = $1)
				AND d.is_active = TRUE
				AND (d.expires_at IS NULL OR d.expires_at > NOW())
			ORDER BY
				(d.customer_id = $1) DESC,     -- Prioritize customer-specific discounts
				d.discount_percentage DESC,    -- Then highest discount
				d.expires_at ASC NULLS LAST   -- Then soonest to expire
			LIMIT 1
		) best_discount ON TRUE
		LEFT JOIN LATERAL (
			SELECT pb.id as bundle_id, pb.discount_percentage as bundle_discount
			FROM product_bundles pb
			WHERE pb.product_ids ? p.id::text
				AND pb.is_active = TRUE
				AND (pb.expires_at IS NULL OR pb.expires_at > NOW())
			ORDER BY pb.discount_percentage DESC
			LIMIT 1
		) bundle_info ON TRUE
	`

	// Get total count
	countQuery := fmt.Sprintf("SELECT COUNT(DISTINCT p.id) %s WHERE %s", baseQuery, whereClause)
	var total int
	err := s.db.Get(&total, countQuery, countArgs...)
	if err != nil {
		return nil, fmt.Errorf("failed to get total count: %w", err)
	}
	
	// Get paginated product data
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
			pm.average_rating,
			CASE WHEN best_discount.id IS NOT NULL THEN TRUE ELSE FALSE END as has_discount,
			best_discount.discount_type,
			best_discount.discount_percentage,
			CASE 
				WHEN best_discount.discount_percentage IS NOT NULL AND pp.base_price IS NOT NULL 
				THEN pp.base_price * (1 - best_discount.discount_percentage / 100.0)
				ELSE pp.base_price
			END as discounted_price
		%s
		WHERE %s
		ORDER BY 
			CASE WHEN best_discount.id IS NOT NULL THEN 0 ELSE 1 END,  -- Prioritize discounted items
			CASE WHEN bundle_info.bundle_id IS NOT NULL THEN 0 ELSE 1 END, -- Then bundle items
			pm.sales_velocity_30d DESC NULLS LAST,                    -- Then by sales velocity
			p.created_at DESC
		LIMIT $%d OFFSET $%d
	`, baseQuery, whereClause, argIndex, argIndex+1)

	dataArgs = append(dataArgs, perPage, offset)

	var cards []*models.ShopProductCard
	err = s.db.Select(&cards, dataQuery, dataArgs...)
	if err != nil {
		return nil, fmt.Errorf("failed to get product cards: %w", err)
	}

	// Get active bundles 
	var bundles []*models.ShopProductBundle

	bundleQuery := `
		SELECT DISTINCT
			pb.id as bundle_id,
			pb.discount_percentage,
			'BASKET_AFFINITY' as discount_type
		FROM product_bundles pb
		WHERE pb.is_active = TRUE
			AND (pb.expires_at IS NULL OR pb.expires_at > NOW())
		ORDER BY pb.discount_percentage DESC
	`

	type BundleInfo struct {
		BundleID           int     `db:"bundle_id"`
		DiscountPercentage float64 `db:"discount_percentage"`
		DiscountType       string  `db:"discount_type"`
	}

	var bundleInfos []BundleInfo
	err = s.db.Select(&bundleInfos, bundleQuery)
	if err != nil {
		return nil, fmt.Errorf("failed to get bundle info: %w", err)
	}

	// For each bundle, get the products
	for _, bundleInfo := range bundleInfos {
		// Get product IDs from the bundle
		var productIDsJSON string
		err = s.db.Get(&productIDsJSON, "SELECT product_ids FROM product_bundles WHERE id = $1", bundleInfo.BundleID)
		if err != nil {
			continue // Skip this bundle if we can't get product IDs
		}
		
		var productIDs []int
		err = json.Unmarshal([]byte(productIDsJSON), &productIDs)
		if err != nil {
			continue // Skip this bundle if JSON is malformed
		}
		
		if len(productIDs) == 0 {
			continue // Skip empty bundles
		}
		
		// Get products for this bundle
		productQuery := `
			SELECT 
				p.id as product_id,
				p.name as product_name,
				pi.image_url,
				s.quantity,
				p.is_available,
				pp.base_price
			FROM products p
			LEFT JOIN product_images pi ON p.id = pi.product_id
			LEFT JOIN stocks s ON p.id = s.product_id
			LEFT JOIN product_pricing pp ON p.id = pp.product_id
			WHERE p.id = ANY($1)
				AND p.is_available = TRUE
		`
		
		var bundleProducts []models.BundleProduct
		err = s.db.Select(&bundleProducts, productQuery, pq.Array(productIDs))
		if err != nil {
			continue // Skip this bundle if we can't get products
		}
		
		// Calculate totals
		var originalTotal float64
		for _, product := range bundleProducts {
			if product.BasePrice != nil {
				originalTotal += *product.BasePrice
			}
		}
		
		discountedTotal := originalTotal * (1 - bundleInfo.DiscountPercentage/100.0)
		savingsAmount := originalTotal - discountedTotal
		
		bundle := &models.ShopProductBundle{
			BundleID:           bundleInfo.BundleID,
			DiscountType:       bundleInfo.DiscountType,
			DiscountPercentage: bundleInfo.DiscountPercentage,
			Products:           bundleProducts,
			OriginalTotal:      originalTotal,
			DiscountedTotal:    discountedTotal,
			SavingsAmount:      savingsAmount,
		}
		
		bundles = append(bundles, bundle)
	}
	
	totalPages := int(math.Ceil(float64(total) / float64(perPage)))

	result := &models.ShopProductPage{
		Cards:      cards,
		Bundles:    bundles,
		Page:       pageID,
		PerPage:    perPage,
		Total:      total,
		TotalPages: totalPages,
		HasNext:    pageID < totalPages,
		HasPrev:    pageID > 1,
		SearchID:   searchID,
	}

	return result, nil
}

func (s *ProductService) GetProductWithDetails(productID int, customerID int, searchID *int) (*models.ShopProductDetails, error) {
	// Record search click if this came from search results
	if searchID != nil {
		err := s.RecordSearchClick(customerID, *searchID, productID)
		if err != nil {
			// Log error but don't fail the request
			fmt.Printf("Warning: failed to record search click: %v\n", err)
		}
	}
	
	query := `
		SELECT 
			p.id, p.category_id, p.brand_id, p.name, p.description, 
			p.is_available, p.attributes, p.created_at, p.updated_at,
			c.name as category_name,
			b.name as brand_name,
			pi.image_url,
			pp.base_price,
			CASE WHEN s.quantity > 0 THEN TRUE ELSE FALSE END as in_stock,
			pm.average_rating, pm.review_count,
			CASE WHEN best_discount.id IS NOT NULL THEN TRUE ELSE FALSE END as has_discount,
			COALESCE(best_discount.discount_type, '') as discount_type,
			best_discount.discount_percentage,
			CASE 
				WHEN best_discount.discount_percentage IS NOT NULL AND pp.base_price IS NOT NULL 
				THEN pp.base_price * (1 - best_discount.discount_percentage / 100.0)
				ELSE pp.base_price
			END as discounted_price,
			CASE 
				WHEN best_discount.discount_type = 'CUSTOMER_RANKING' THEN 'Personalized for you'
				WHEN best_discount.discount_type = 'PURCHASE_FREQUENCY' THEN 'Frequent buyer discount'
				WHEN best_discount.discount_type = 'CLEARANCE' THEN 'Clearance sale'
				WHEN best_discount.discount_type = 'FAST_VELOCITY' THEN 'Popular item discount'
				WHEN best_discount.discount_type = 'BASKET_AFFINITY' THEN 'Bundle discount available'
				ELSE NULL
			END as discount_reason,
			best_discount.expires_at as discount_expires_at
		FROM products p
		LEFT JOIN categories c ON p.category_id = c.id
		LEFT JOIN brands b ON p.brand_id = b.id
		LEFT JOIN product_images pi ON p.id = pi.product_id
		LEFT JOIN product_pricing pp ON p.id = pp.product_id
		LEFT JOIN stocks s ON p.id = s.product_id
		LEFT JOIN product_metrics pm ON p.id = pm.product_id
		LEFT JOIN LATERAL (
			SELECT d.id, d.discount_type, d.discount_percentage, d.expires_at
			FROM discounts d
			WHERE d.product_id = p.id
				AND (d.customer_id IS NULL OR d.customer_id = $2)
				AND d.is_active = TRUE
				AND (d.expires_at IS NULL OR d.expires_at > NOW())
			ORDER BY
				(d.customer_id = $2) DESC,     -- Customer-specific first
				d.discount_percentage DESC,    -- Highest discount
				d.expires_at ASC NULLS LAST   -- Soonest to expire
			LIMIT 1
		) best_discount ON TRUE
		WHERE p.id = $1
	`
	
	var details models.ShopProductDetails
	err := s.db.Get(&details, query, productID, customerID)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("product with id %d not found", productID)
		}
		return nil, fmt.Errorf("failed to get product details: %w", err)
	}
	
	details.SearchID = searchID

	// Get reviews for this specific product
	reviewQuery := `
		SELECT r.id, r.customer_id, r.product_id, r.rating, r.comment, r.created_at, r.updated_at
		FROM reviews r
		WHERE r.product_id = $1
		ORDER BY r.created_at DESC
		LIMIT 50
	`

	var reviews []models.Review
	err = s.db.Select(&reviews, reviewQuery, productID)
	if err != nil && err != sql.ErrNoRows {
		return nil, fmt.Errorf("failed to get product reviews: %w", err)
	}
	details.Reviews = reviews

	// Get active bundles that contain this product
	bundleQuery := `
		SELECT 
			pb.id as bundle_id,
			pb.discount_percentage,
			'BASKET_AFFINITY' as discount_type,
			pb.product_ids
		FROM product_bundles pb
		WHERE pb.product_ids ? $1::text
			AND pb.is_active = TRUE
			AND (pb.expires_at IS NULL OR pb.expires_at > NOW())
		ORDER BY pb.discount_percentage DESC
		LIMIT 10
	`

	type BundleData struct {
		BundleID           int     `db:"bundle_id"`
		DiscountPercentage float64 `db:"discount_percentage"`
		DiscountType       string  `db:"discount_type"`
		ProductIDsJSON     string  `db:"product_ids"`
	}
	
	var bundleData []BundleData
	err = s.db.Select(&bundleData, bundleQuery, productID)
	if err != nil && err != sql.ErrNoRows {
		return nil, fmt.Errorf("failed to get product bundles: %w", err)
	}
	
	var availableBundles []models.ShopProductBundle
	
	// Process each bundle
	for _, bundle := range bundleData {
		var productIDs []int
		err = json.Unmarshal([]byte(bundle.ProductIDsJSON), &productIDs)
		if err != nil {
			continue // Skip malformed bundles
		}
		
		if len(productIDs) == 0 {
			continue // Skip empty bundles
		}
		
		// Get all products in this bundle
		bundleProductQuery := `
			SELECT 
				p.id as product_id,
				p.name as product_name,
				pi.image_url,
				s.quantity,
				p.is_available,
				pp.base_price
			FROM products p
			LEFT JOIN product_images pi ON p.id = pi.product_id
			LEFT JOIN stocks s ON p.id = s.product_id
			LEFT JOIN product_pricing pp ON p.id = pp.product_id
			WHERE p.id = ANY($1)
				AND p.is_available = TRUE
			ORDER BY p.name
		`
		
		var bundleProducts []models.BundleProduct
		err = s.db.Select(&bundleProducts, bundleProductQuery, pq.Array(productIDs))
		if err != nil {
			continue // Skip this bundle if we can't get products
		}
		
		// Only include bundles that have all products available
		if len(bundleProducts) != len(productIDs) {
			continue
		}
		
		// Calculate totals
		var originalTotal float64
		for _, product := range bundleProducts {
			if product.BasePrice != nil {
				originalTotal += *product.BasePrice
			}
		}
		
		if originalTotal == 0 {
			continue // Skip bundles with no pricing
		}
		
		discountedTotal := originalTotal * (1 - bundle.DiscountPercentage/100.0)
		savingsAmount := originalTotal - discountedTotal
		
		bundleInfo := models.ShopProductBundle{
			BundleID:           bundle.BundleID,
			DiscountType:       bundle.DiscountType,
			DiscountPercentage: bundle.DiscountPercentage,
			Products:           bundleProducts,
			OriginalTotal:      originalTotal,
			DiscountedTotal:    discountedTotal,
			SavingsAmount:      savingsAmount,
		}
		
		availableBundles = append(availableBundles, bundleInfo)
	}
	
	details.AvailableBundles = availableBundles
	
	return &details, nil
}

func (s *ProductService) AddToWishlist(customerID int, productID int) error {
	// First, verify that the product exists and is available
	var exists bool
	checkQuery := `SELECT EXISTS(SELECT 1 FROM products WHERE id = $1 AND is_available = TRUE)`
	err := s.db.Get(&exists, checkQuery, productID)
	if err != nil {
		return fmt.Errorf("failed to check product existence: %w", err)
	}
	
	if !exists {
		return fmt.Errorf("product with id %d not found or not available", productID)
	}
	
	// Add to wishlist with conflict handling
	query := `
		INSERT INTO wishlist_items (customer_id, product_id, created_at)
		VALUES ($1, $2, NOW())
		ON CONFLICT (customer_id, product_id) DO UPDATE SET
			created_at = NOW()
	`
	
	_, err = s.db.Exec(query, customerID, productID)
	if err != nil {
		return fmt.Errorf("failed to add to wishlist: %w", err)
	}

	return nil
}

func (s *ProductService) RemoveFromWishlist(customerID int, productID int) error {
	query := `
		DELETE FROM wishlist_items 
		WHERE customer_id = $1 AND product_id = $2
	`
	
	result, err := s.db.Exec(query, customerID, productID)
	if err != nil {
		return fmt.Errorf("failed to remove from wishlist: %w", err)
	}
	
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get affected rows: %w", err)
	}
	
	if rowsAffected == 0 {
		return fmt.Errorf("product not found in wishlist")
	}
	
	return nil
}

func (s *ProductService) GetCustomerWishlist(customerID int, page int, perPage int) (*models.ShopProductPage, error) {
	offset := (page - 1) * perPage

	// Get total count
	var total int
	countQuery := `SELECT COUNT(*) FROM wishlist_items WHERE customer_id = $1`
	err := s.db.Get(&total, countQuery, customerID)
	if err != nil {
		return nil, fmt.Errorf("failed to get wishlist count: %w", err)
	}

	// Get wishlist items with product details
	dataQuery := `
		SELECT 
			p.id as product_id,
			p.name as product_name,
			c.name as category_name,
			b.name as brand_name,
			pi.image_url,
			pp.base_price,
			s.quantity,
			p.is_available,
			pm.average_rating,
			CASE WHEN d.id IS NOT NULL THEN TRUE ELSE FALSE END as has_discount,
			d.discount_percentage,
			CASE WHEN d.discount_percentage IS NOT NULL AND pp.base_price IS NOT NULL THEN 
				pp.base_price * (1 - d.discount_percentage / 100.0) 
			END as discounted_price
		FROM wishlist_items w
		JOIN products p ON w.product_id = p.id
		LEFT JOIN categories c ON p.category_id = c.id
		LEFT JOIN brands b ON p.brand_id = b.id
		LEFT JOIN product_images pi ON p.id = pi.product_id
		LEFT JOIN product_pricing pp ON p.id = pp.product_id
		LEFT JOIN stocks s ON p.id = s.product_id
		LEFT JOIN product_metrics pm ON p.id = pm.product_id
		LEFT JOIN discounts d ON p.id = d.product_id 
			AND (d.customer_id IS NULL OR d.customer_id = $1)
			AND d.is_active = TRUE 
			AND (d.expires_at IS NULL OR d.expires_at > NOW())
		WHERE w.customer_id = $1
		ORDER BY w.created_at DESC
		LIMIT $2 OFFSET $3
	`

	var cards []*models.ShopProductCard
	err = s.db.Select(&cards, dataQuery, customerID, perPage, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to get wishlist items: %w", err)
	}

	totalPages := int(math.Ceil(float64(total) / float64(perPage)))

	result := &models.ShopProductPage{
		Cards:      cards,
		Bundles:    []*models.ShopProductBundle{}, // Empty for wishlist
		Page:       page,
		PerPage:    perPage,
		Total:      total,
		TotalPages: totalPages,
		HasNext:    page < totalPages,
		HasPrev:    page > 1,
	}

	return result, nil
}

func (s *ProductService) ReviewProduct(review models.Review) error {
	tx, err := s.db.Beginx()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	// 1. Verify user has purchased the product
	var count int
	query := `
		SELECT COUNT(*)
		FROM sales
		WHERE product_id = $1 AND order_item_id IN (
			SELECT id FROM order_items WHERE order_id IN (
				SELECT id FROM orders WHERE customer_id = $2 AND status = 'completed'
			)
		)
	`
	err = tx.QueryRowx(query, review.ProductID, review.CustomerID).Scan(&count)
	if err != nil {
		return err
	}
	if count == 0 {
		return fmt.Errorf("user has not purchased this product")
	}

	// 2. Upsert review (insert or update)
	var exists bool
	checkQuery := `
		SELECT EXISTS (
			SELECT 1 FROM reviews WHERE customer_id = $1 AND product_id = $2
		)
	`
	err = tx.QueryRowx(checkQuery, review.CustomerID, review.ProductID).Scan(&exists)
	if err != nil {
		return err
	}

	if exists {
		updateQuery := `
			UPDATE reviews
			SET rating = $1, comment = $2
			WHERE customer_id = $3 AND product_id = $4
		`
		_, err = tx.Exec(updateQuery,
			review.Rating, review.Comment, review.CustomerID, review.ProductID)
		if err != nil {
			return err
		}
	} else {
		insertQuery := `
			INSERT INTO reviews (customer_id, product_id, rating, comment)
			VALUES ($1, $2, $3, $4)
		`
		_, err = tx.Exec(insertQuery,
			review.CustomerID, review.ProductID, review.Rating, review.Comment)
		if err != nil {
			return err
		}
	}

	// 3. Update product_metrics (average_rating and review_count)
	var avgRating float64
	var totalReviews int
	aggQuery := `
		SELECT COALESCE(AVG(rating), 0), COUNT(*)
		FROM reviews
		WHERE product_id = $1
	`
	err = tx.QueryRowx(aggQuery, review.ProductID).Scan(&avgRating, &totalReviews)
	if err != nil {
		return err
	}

	updateMetrics := `
		UPDATE product_metrics
		SET average_rating = $1, review_count = $2, updated_at = NOW()
		WHERE product_id = $3
	`
	_, err = tx.Exec(updateMetrics, avgRating, totalReviews, review.ProductID)
	if err != nil {
		return err
	}

	return tx.Commit()
}


// RecordSearchQuery logs a customer's search query
func (s *ProductService) RecordSearchQuery(customerID int, query string) (int, error) {
	// Trim and validate query
	query = strings.TrimSpace(query)
	if query == "" {
		return 0, fmt.Errorf("search query cannot be empty")
	}
	
	insertQuery := `
		INSERT INTO customer_search_queries (customer_id, query, created_at)
		VALUES ($1, $2, NOW())
		RETURNING id
	`
	
	var searchID int
	err := s.db.Get(&searchID, insertQuery, customerID, query)
	if err != nil {
		return 0, fmt.Errorf("failed to record search query: %w", err)
	}
	
	return searchID, nil
}

// RecordSearchClick records when a customer clicks on a product from search results
func (s *ProductService) RecordSearchClick(customerID int, searchID int, productID int) error {
	// Verify that the search exists and belongs to the customer
	var exists bool
	verifyQuery := `
		SELECT EXISTS(
			SELECT 1 FROM customer_search_queries 
			WHERE id = $1 AND customer_id = $2
		)
	`
	err := s.db.Get(&exists, verifyQuery, searchID, customerID)
	if err != nil {
		return fmt.Errorf("failed to verify search query: %w", err)
	}
	
	if !exists {
		return fmt.Errorf("search query %d not found for customer %d", searchID, customerID)
	}
	
	// Verify product exists
	var productExists bool
	productQuery := `SELECT EXISTS(SELECT 1 FROM products WHERE id = $1)`
	err = s.db.Get(&productExists, productQuery, productID)
	if err != nil {
		return fmt.Errorf("failed to verify product: %w", err)
	}
	
	if !productExists {
		return fmt.Errorf("product %d not found", productID)
	}
	
	// Record the click (using ON CONFLICT to handle duplicates)
	clickQuery := `
		INSERT INTO customer_search_clicks (customer_id, search_id, product_id, created_at)
		VALUES ($1, $2, $3, NOW())
		ON CONFLICT (customer_id, search_id, product_id) DO NOTHING
	`
	
	_, err = s.db.Exec(clickQuery, customerID, searchID, productID)
	if err != nil {
		return fmt.Errorf("failed to record search click: %w", err)
	}
	
	return nil
}

// TrackProductPageInteraction tracks customer interactions on product pages
func (s *ProductService) TrackProductPageInteraction(customerID int, productID int, timeSpentOnReviews *int, timeSpentOnImages *int, totalTimeSpent int, imagesViewedCount int) error {
	// Verify product exists
	var productExists bool
	productQuery := `SELECT EXISTS(SELECT 1 FROM products WHERE id = $1)`
	err := s.db.Get(&productExists, productQuery, productID)
	if err != nil {
		return fmt.Errorf("failed to verify product: %w", err)
	}
	
	if !productExists {
		return fmt.Errorf("product %d not found", productID)
	}
	
	// Calculate bounce rate (consider < 30 seconds as bounce)
	bounceRate := totalTimeSpent < 30
	
	// Use UPSERT to handle multiple visits to the same product
	upsertQuery := `
		INSERT INTO customer_page_views (
			customer_id, product_id, images_viewed_count, bounce_rate,
			time_spent_on_reviews, time_spent_on_images, 
			total_time_spent_on_product_page, created_at, updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, NOW(), NOW())
		ON CONFLICT (customer_id, product_id) DO UPDATE SET
			images_viewed_count = customer_page_views.images_viewed_count + EXCLUDED.images_viewed_count,
			bounce_rate = EXCLUDED.bounce_rate,
			time_spent_on_reviews = COALESCE(EXCLUDED.time_spent_on_reviews, customer_page_views.time_spent_on_reviews),
			time_spent_on_images = COALESCE(EXCLUDED.time_spent_on_images, customer_page_views.time_spent_on_images),
			total_time_spent_on_product_page = customer_page_views.total_time_spent_on_product_page + EXCLUDED.total_time_spent_on_product_page,
			updated_at = NOW()
	`
	
	_, err = s.db.Exec(upsertQuery, customerID, productID, imagesViewedCount, bounceRate, timeSpentOnReviews, timeSpentOnImages, totalTimeSpent)
	if err != nil {
		return fmt.Errorf("failed to track product page interaction: %w", err)
	}
	
	return nil
}

// GetCustomerSearchHistory retrieves a customer's recent search queries
func (s *ProductService) GetCustomerSearchHistory(customerID int, limit int) ([]models.CustomerSearchQuery, error) {
	if limit <= 0 {
		limit = 10 // Default limit
	}
	
	query := `
		SELECT id, customer_id, query, created_at
		FROM customer_search_queries
		WHERE customer_id = $1
		ORDER BY created_at DESC
		LIMIT $2
	`
	
	var searches []models.CustomerSearchQuery
	err := s.db.Select(&searches, query, customerID, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get search history: %w", err)
	}
	
	return searches, nil
}





