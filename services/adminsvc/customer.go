package adminsvc

import (
	"fmt"
	"math"
	"rubicon/models"
	"rubicon/util/logging"
	"strings"

	"github.com/jmoiron/sqlx"
)

type CustomerService struct {
	db *sqlx.DB
}

func NewCustomerService(db *sqlx.DB) *CustomerService {
	return &CustomerService{db: db}
}

func (s *CustomerService) GetAllCustomers(pageID int, perPage int, search string, sortBy string, active *bool) (*models.DashboardCustomerPage, error) {
	offset := (pageID - 1) * perPage

	// Build WHERE clause with filters
	whereConditions := []string{}
	args := []interface{}{}
	argIndex := 1

	if search != "" {
		whereConditions = append(whereConditions, fmt.Sprintf("(c.username ILIKE $%d OR c.email ILIKE $%d OR cp.firstname ILIKE $%d OR cp.lastname ILIKE $%d)", argIndex, argIndex, argIndex, argIndex))
		searchPattern := "%" + search + "%"
		args = append(args, searchPattern)
		argIndex++
	}

	if active != nil {
		whereConditions = append(whereConditions, fmt.Sprintf("c.is_active = $%d", argIndex))
		args = append(args, *active)
		argIndex++
	}

	whereClause := ""
	if len(whereConditions) > 0 {
		whereClause = "WHERE " + strings.Join(whereConditions, " AND ")
	}

	// Determine sort order
	var orderBy string
	switch sortBy {
	case "total_spent":
		orderBy = "ORDER BY total_spent DESC NULLS LAST"
	case "total_orders":
		orderBy = "ORDER BY total_orders DESC"
	case "join_date":
		orderBy = "ORDER BY c.created_at ASC"
	case "recent":
		orderBy = "ORDER BY c.created_at DESC"
	default:
		orderBy = "ORDER BY c.created_at DESC"
	}

	// Get total count
	countQuery := fmt.Sprintf(`
		SELECT COUNT(DISTINCT c.id)
		FROM customers c
		LEFT JOIN customer_profiles cp ON c.id = cp.customer_id
		%s
	`, whereClause)

	var total int
	err := s.db.Get(&total, countQuery, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to get total count: %w", err)
	}

	// Get paginated data with comprehensive customer metrics
	dataQuery := fmt.Sprintf(`
		SELECT 
			c.id as customer_id,
			c.username,
			c.email,
			cp.firstname,
			cp.lastname,
			cp.phone,
			c.is_active,
			c.email_verified_at::text as email_verified_at,
			c.created_at::date::text as join_date,
			
			-- Order metrics
			COALESCE(order_stats.total_orders, 0) as total_orders,
			COALESCE(order_stats.total_spent, 0) as total_spent,
			
			-- Engagement metrics
			COALESCE(engagement.reviews_written, 0) as reviews_written,
			COALESCE(engagement.wishlist_items, 0) as wishlist_items,
			
		FROM customers c
		LEFT JOIN customer_profiles cp ON c.id = cp.customer_id
		
		-- Order statistics
		LEFT JOIN (
			SELECT 
				customer_id,
				COUNT(*) as total_orders,
				SUM(total_amount) as total_spent,
				MAX(created_at::date) as last_order_date
			FROM orders
			WHERE status = 'completed'
			GROUP BY customer_id
		) order_stats ON c.id = order_stats.customer_id
		
		-- Engagement metrics
		LEFT JOIN (
			SELECT 
				customer_id,
				COUNT(DISTINCT reviews.id) as reviews_written,
				COUNT(DISTINCT wishlist_items.id) as wishlist_items
			FROM customers cust
			LEFT JOIN reviews ON cust.id = reviews.customer_id
			LEFT JOIN wishlist_items ON cust.id = wishlist_items.customer_id
			GROUP BY customer_id
		) engagement ON c.id = engagement.customer_id
		
		%s
		%s
		LIMIT $%d OFFSET $%d
	`, whereClause, orderBy, argIndex, argIndex+1)

	args = append(args, perPage, offset)

	var rows []*models.DashboardCustomerRow
	err = s.db.Select(&rows, dataQuery, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to get customer rows: %w", err)
	}

	totalPages := int(math.Ceil(float64(total) / float64(perPage)))

	result := &models.DashboardCustomerPage{
		Rows:       rows,
		Page:       pageID,
		PerPage:    perPage,
		Total:      total,
		TotalPages: totalPages,
		HasNext:    pageID < totalPages,
		HasPrev:    pageID > 1,
	}

	return result, nil
}

func (s *CustomerService) GetCustomerByID(id int) (*models.CustomerDetail, error) {
	// Main customer query with profile data
	customerQuery := `
		SELECT 
			c.id, c.username, c.email, c.is_active, c.email_verified_at, 
			c.created_at, c.updated_at,
			cp.firstname, cp.lastname, cp.phone, cp.address
		FROM customers c
		LEFT JOIN customer_profiles cp ON c.id = cp.customer_id
		WHERE c.id = $1
	`

	var customer models.CustomerDetail
	err := s.db.Get(&customer, customerQuery, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get customer: %w", err)
	}

	// Get purchase behavior metrics
	err = s.getPurchaseBehavior(&customer, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get purchase behavior: %w", err)
	}

	// Get engagement behavior
	err = s.getEngagementBehavior(&customer, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get engagement behavior: %w", err)
	}

	// Get discount analytics
	err = s.getInterestRankings(&customer, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get discount analytics: %w", err)
	}

	return &customer, nil
}

func (s *CustomerService) getPurchaseBehavior(customer *models.CustomerDetail, customerID int) error {
	// Purchase frequency data
	purchaseFreqQuery := `
		SELECT product_id, purchase_count, first_purchase_at, last_purchase_at,
			   average_days_between_purchases, frequency_score, frequency_rank, 
			   frequency_rank_percentile, updated_at
		FROM customer_purchase_frequency
		WHERE customer_id = $1
		ORDER BY purchase_count DESC
	`

	err := s.db.Select(&customer.PurchaseFrequency, purchaseFreqQuery, customerID)
	if err != nil {
		return err
	}

	// Overall purchase statistics
	purchaseStatsQuery := `
		SELECT 
			COUNT(DISTINCT o.id) as total_orders,
			COALESCE(SUM(o.total_amount), 0) as total_spent,
			COALESCE(AVG(o.total_amount), 0) as average_order_value,
			COALESCE(EXTRACT(DAYS FROM NOW() - MAX(o.created_at)), 0)::int as days_since_last_purchase
		FROM orders o
		WHERE o.customer_id = $1 AND o.status = 'completed'
	`

	var stats struct {
		TotalOrders           int     `db:"total_orders"`
		TotalSpent            float64 `db:"total_spent"`
		AverageOrderValue     float64 `db:"average_order_value"`
		DaysSinceLastPurchase *int    `db:"days_since_last_purchase"`
	}

	err = s.db.Get(&stats, purchaseStatsQuery, customerID)
	if err != nil {
		return err
	}

	customer.TotalOrders = stats.TotalOrders
	customer.TotalSpent = stats.TotalSpent
	customer.AverageOrderValue = stats.AverageOrderValue
	customer.DaysSinceLastPurchase = stats.DaysSinceLastPurchase

	return nil
}

func (s *CustomerService) getEngagementBehavior(customer *models.CustomerDetail, customerID int) error {
	// Page views with aggregated metrics
	pageViewQuery := `
		SELECT 
			cpv.product_id,
			p.name as product_name,
			COUNT(*) as view_count,
			SUM(COALESCE(cpv.total_time_spent_on_product_page, 0)) as total_time_spent,
			CASE 
				WHEN COUNT(*) > 0 THEN 
					SUM(COALESCE(cpv.total_time_spent_on_product_page, 0))::float / COUNT(*)
				ELSE 0 
			END as avg_time_per_view,
			SUM(COALESCE(cpv.images_viewed_count, 0)) as images_viewed_count,
			AVG(COALESCE(cpv.time_spent_on_reviews, 0)) as time_spent_on_reviews,
			AVG(COALESCE(cpv.time_spent_on_images, 0)) as time_spent_on_images,
			COUNT(CASE WHEN cpv.bounce_rate = true THEN 1 END)::float / COUNT(*) as bounce_rate,
			MAX(cpv.updated_at) as last_viewed_at
		FROM customer_page_views cpv
		JOIN products p ON cpv.product_id = p.id
		WHERE cpv.customer_id = $1
		GROUP BY cpv.product_id, p.name
		ORDER BY view_count DESC, total_time_spent DESC
	`

	err := s.db.Select(&customer.PageViews, pageViewQuery, customerID)
	if err != nil {
		return err
	}

	// Search behavior
	searchQuery := `
		SELECT 
			csq.query,
			COUNT(csq.id) as search_count,
			COUNT(csc.id) as clicks_count,
			CASE 
				WHEN COUNT(csq.id) > 0 THEN 
					COUNT(csc.id)::float / COUNT(csq.id)
				ELSE 0 
			END as click_through_rate,
			p.name as most_clicked_product,
			MAX(csq.created_at) as last_search_date
		FROM customer_search_queries csq
		LEFT JOIN customer_search_clicks csc ON csq.id = csc.search_id
		LEFT JOIN (
			SELECT 
				csc2.search_id,
				p2.name,
				ROW_NUMBER() OVER (PARTITION BY csc2.search_id ORDER BY COUNT(*) DESC) as rn
			FROM customer_search_clicks csc2
			JOIN products p2 ON csc2.product_id = p2.id
			GROUP BY csc2.search_id, p2.name
		) p ON csq.id = p.search_id AND p.rn = 1
		WHERE csq.customer_id = $1
		GROUP BY csq.query, p.name
		ORDER BY search_count DESC, last_search_date DESC
	`

	err = s.db.Select(&customer.SearchQueries, searchQuery, customerID)
	if err != nil {
		return err
	}

	// Wishlist behavior
	wishlistQuery := `
		SELECT 
			wi.product_id,
			p.name as product_name,
			wi.created_at as added_at,
			EXTRACT(DAYS FROM NOW() - wi.created_at)::int as days_in_wishlist,
			COALESCE(pv.view_count, 0) as views_since_added,
			CASE WHEN s.product_id IS NOT NULL THEN true ELSE false END as has_purchased
		FROM wishlist_items wi
		JOIN products p ON wi.product_id = p.id
		LEFT JOIN (
			SELECT product_id, COUNT(*) as view_count
			FROM customer_page_views
			WHERE customer_id = $1
			GROUP BY product_id
		) pv ON wi.product_id = pv.product_id
		LEFT JOIN (
			SELECT DISTINCT s.product_id
			FROM sales s
			JOIN orders o ON s.order_id = o.id
			WHERE o.customer_id = $1 AND o.status = 'completed'
		) s ON wi.product_id = s.product_id
		WHERE wi.customer_id = $1
		ORDER BY wi.created_at DESC
	`

	err = s.db.Select(&customer.WishlistItems, wishlistQuery, customerID)
	if err != nil {
		return err
	}

	// Reviews written count
	reviewCountQuery := `
		SELECT COUNT(*) FROM reviews WHERE customer_id = $1
	`

	err = s.db.Get(&customer.ReviewsWritten, reviewCountQuery, customerID)
	if err != nil {
		return err
	}

	return nil
}

func (s *CustomerService) getInterestRankings(customer *models.CustomerDetail, customerID int) error {
	// Interest rankings
	rankingQuery := `
		SELECT 
			id, customer_id, product_id, wishlist_duration_days, wishlist_views,
			wishlist_score, wishlist_rank, search_frequency, search_recency,
			search_score, search_rank, total_time_spent, page_view_count,
			time_score, time_rank, composite_interest_score, interest_percentile,
			discount_tier, last_calculated
		FROM customer_rankings
		WHERE customer_id = $1
		ORDER BY composite_interest_score DESC
	`

	err := s.db.Select(&customer.InterestRankings, rankingQuery, customerID)
	if err != nil {
		return err
	}

	// Discount statistics
	discountStatsQuery := `
		SELECT 
			COUNT(DISTINCT d.id) as discounts_offered,
			COUNT(DISTINCT du.id) as discounts_used
		FROM discounts d
		LEFT JOIN discount_usages du ON d.id = du.discount_id AND du.customer_id = $1
		WHERE d.customer_id = $1 OR d.customer_id IS NULL
	`

	var discountStats struct {
		DiscountsOffered int `db:"discounts_offered"`
		DiscountsUsed    int `db:"discounts_used"`
	}

	err = s.db.Get(&discountStats, discountStatsQuery, customerID)
	if err != nil {
		return err
	}

	customer.DiscountsOffered = discountStats.DiscountsOffered
	customer.DiscountsUsed = discountStats.DiscountsUsed

	return nil
}

// =============================================================================
// CUSTOMER PURCHASE FREQUENCY MANAGEMENT
// =============================================================================

// UpdatePurchaseFrequencies updates all customer purchase frequencies
func (s *CustomerService) UpdatePurchaseFrequencies() error {
	query := `
		INSERT INTO customer_purchase_frequency (
			customer_id, 
			product_id, 
			purchase_count, 
			first_purchase_at, 
			last_purchase_at,
			average_days_between_purchases,
			updated_at
		)
		SELECT 
			o.customer_id,
			oi.product_id,
			COUNT(*) as purchase_count,
			MIN(o.created_at) as first_purchase_at,
			MAX(o.created_at) as last_purchase_at,
			CASE 
				WHEN COUNT(*) <= 1 THEN NULL
				ELSE EXTRACT(EPOCH FROM (MAX(o.created_at) - MIN(o.created_at)))::numeric / 86400 / (COUNT(*) - 1)
			END as average_days_between_purchases,
			NOW() as updated_at
		FROM orders o
		JOIN order_items oi ON o.id = oi.order_id
		WHERE o.status = 'completed'
		GROUP BY o.customer_id, oi.product_id
		ON CONFLICT (customer_id, product_id)
		DO UPDATE SET
			purchase_count = EXCLUDED.purchase_count,
			first_purchase_at = EXCLUDED.first_purchase_at,
			last_purchase_at = EXCLUDED.last_purchase_at,
			average_days_between_purchases = EXCLUDED.average_days_between_purchases,
			updated_at = EXCLUDED.updated_at
	`
	
	_, err := s.db.Exec(query)
	if err != nil {
		return fmt.Errorf("failed to batch update purchase frequencies: %w", err)
	}
	
	return nil
}

// ComputeFrequencyScoresAndRanks calculates frequency scores and ranks for all customers
func (s *CustomerService) ComputeFrequencyScoresAndRanks() error {
	query := `
		WITH frequency_calculations AS (
			SELECT 
				customer_id,
				product_id,
				purchase_count,
				average_days_between_purchases,
				
				-- Frequency Score Calculation (0-100)
				CASE 
					WHEN purchase_count = 1 THEN 10  -- Single purchase gets base score
					WHEN average_days_between_purchases IS NULL THEN 10
					ELSE 
						-- Score based on purchase count (40%) + recency frequency (60%)
						LEAST(100, 
							(LEAST(purchase_count, 10) * 4) +  -- Purchase count component (max 40)
							(GREATEST(0, 60 - (LEAST(average_days_between_purchases, 365) / 6.08))) -- Frequency component (max 60)
						)
				END as frequency_score
			FROM customer_purchase_frequency
		),
		
		ranked_frequencies AS (
			SELECT 
				*,
				-- Calculate ranks (1 = highest frequency score)
				DENSE_RANK() OVER (ORDER BY frequency_score DESC) as frequency_rank,
				-- Calculate percentiles
				PERCENT_RANK() OVER (ORDER BY frequency_score) * 100 as frequency_rank_percentile
			FROM frequency_calculations
		)
		
		UPDATE customer_purchase_frequency cpf
		SET 
			frequency_score = rf.frequency_score,
			frequency_rank = rf.frequency_rank,
			frequency_rank_percentile = rf.frequency_rank_percentile,
			updated_at = NOW()
		FROM ranked_frequencies rf
		WHERE cpf.customer_id = rf.customer_id 
		  AND cpf.product_id = rf.product_id
	`
	
	_, err := s.db.Exec(query)
	if err != nil {
		return fmt.Errorf("failed to compute frequency scores and ranks: %w", err)
	}
	
	return nil
}

// =============================================================================
// CUSTOMER RANKINGS MANAGEMENT
// =============================================================================

// ComputeCustomerRankings creates a unified customer interest ranking system
// This focuses on behavioral metrics rather than purchase frequency
func (s *CustomerService) ComputeCustomerRankings() error {
	logging.Log.Channel("admin").Info("ComputeCustomerRankings started")
	
	query := `
		WITH normalized_metrics AS (
    SELECT 
        c.id AS customer_id,
        p.id AS product_id,
        
		-- Wishlist metrics (per customer per product)
        COALESCE(SUM(EXTRACT(DAYS FROM NOW() - wi.created_at)::INT), 0) AS wishlist_duration_days,
        COALESCE(SUM(COALESCE(cpv.page_view_count, 0)), 0) AS wishlist_views,
        
		-- Search metrics (per customer per product)
        COALESCE(COUNT(DISTINCT csq.id), 0) AS search_frequency,
        COALESCE(EXTRACT(DAYS FROM NOW() - MAX(csq.created_at))::INT, 365) AS search_recency,
        
		-- Engagement metrics (per customer per product)
        COALESCE(SUM(cpv2.total_time_spent_on_product_page), 0) AS total_time_spent,
        COALESCE(COUNT(cpv2.*), 0) AS page_view_count
    FROM customers c
    
	CROSS JOIN products p
    
	-- Wishlist items
    LEFT JOIN wishlist_items wi 
        ON wi.customer_id = c.id AND wi.product_id = p.id
    
		-- Wishlist page views (specific to product)
    LEFT JOIN (
        SELECT 
            customer_id, 
            product_id,
            COUNT(*) AS page_view_count
        FROM customer_page_views
        GROUP BY customer_id, product_id
    ) cpv ON c.id = cpv.customer_id AND p.id = cpv.product_id
    
	-- Search queries (matching product name)
    LEFT JOIN customer_search_queries csq
        ON csq.customer_id = c.id AND csq.query ILIKE '%' || p.name || '%'
    
		-- Engagement page views (specific to product)
    LEFT JOIN customer_page_views cpv2
        ON cpv2.customer_id = c.id AND cpv2.product_id = p.id
    WHERE c.is_active = TRUE
    GROUP BY c.id, p.id
),
score_calculations AS (
    SELECT 
        *,
        -- Wishlist Score (0-100): Duration weight 60%, Views weight 40%
        LEAST(100, 
            (LEAST(wishlist_duration_days / 10.0, 60)) +  -- Max 60 points for duration (10 days = 1 point)
            (LEAST(wishlist_views * 2.0, 40))            -- Max 40 points for views (20 views = 40 points)
        ) AS wishlist_score,
        -- Search Score (0-100): Frequency weight 70%, Recency weight 30%  
        LEAST(100,
            (LEAST(search_frequency * 5.0, 70)) +        -- Max 70 points for frequency (14 searches = 70 points)
            (GREATEST(0, 30 - (search_recency / 12.17))) -- Max 30 points for recency (0 days = 30 points, 365 days = 0 points)
        ) AS search_score,
        -- Time Score (0-100): Time weight 60%, Views weight 40%
        LEAST(100,
            (LEAST(total_time_spent / 600.0, 60)) +      -- Max 60 points for time (10 hours = 60 points)
            (LEAST(page_view_count * 2.0, 40))           -- Max 40 points for views (20 views = 40 points)
        ) AS time_score
    FROM normalized_metrics
),
ranked_scores AS (
    SELECT 
        *,
        -- Rankings per product
        DENSE_RANK() OVER (PARTITION BY product_id ORDER BY wishlist_score DESC) AS wishlist_rank,
        DENSE_RANK() OVER (PARTITION BY product_id ORDER BY search_score DESC) AS search_rank,
        DENSE_RANK() OVER (PARTITION BY product_id ORDER BY time_score DESC) AS time_rank,
        -- Composite Interest Score (weighted average)
        ROUND((wishlist_score * 0.35) + (search_score * 0.35) + (time_score * 0.30), 2) AS composite_interest_score
    FROM score_calculations
),
final_rankings AS (
    SELECT 
        rs.customer_id,
        rs.product_id,
        rs.wishlist_duration_days,
        rs.wishlist_views,
        rs.wishlist_score,
        rs.wishlist_rank,
        rs.search_frequency,
        rs.search_recency,
        rs.search_score,
        rs.search_rank,
        rs.total_time_spent,
        rs.page_view_count,
        rs.time_score,
        rs.time_rank,
        rs.composite_interest_score,
        -- Interest percentile per product
        ROUND(PERCENT_RANK() OVER (PARTITION BY rs.product_id ORDER BY rs.composite_interest_score) * 100) AS interest_percentile,
        -- Discount tier assignment
        CASE 
            WHEN rs.composite_interest_score >= 85 THEN 'high'
            WHEN rs.composite_interest_score >= 65 THEN 'medium' 
            WHEN rs.composite_interest_score >= 40 THEN 'low'
            ELSE 'none'
        END AS discount_tier
    FROM ranked_scores rs
)
INSERT INTO customer_rankings (
    customer_id, product_id, wishlist_duration_days, wishlist_views,
    wishlist_score, wishlist_rank, search_frequency, search_recency,
    search_score, search_rank, total_time_spent, page_view_count,
    time_score, time_rank, composite_interest_score, interest_percentile,
    discount_tier, last_calculated
)
SELECT 
    fr.customer_id, fr.product_id, fr.wishlist_duration_days, fr.wishlist_views,
    fr.wishlist_score, fr.wishlist_rank, fr.search_frequency, fr.search_recency,
    fr.search_score, fr.search_rank, fr.total_time_spent, fr.page_view_count,
    fr.time_score, fr.time_rank, fr.composite_interest_score, fr.interest_percentile,
    fr.discount_tier, NOW()
FROM final_rankings fr
ON CONFLICT (customer_id, product_id) 
DO UPDATE SET
    wishlist_duration_days = EXCLUDED.wishlist_duration_days,
    wishlist_views = EXCLUDED.wishlist_views,
    wishlist_score = EXCLUDED.wishlist_score,
    wishlist_rank = EXCLUDED.wishlist_rank,
    search_frequency = EXCLUDED.search_frequency,
    search_recency = EXCLUDED.search_recency,
    search_score = EXCLUDED.search_score,
    search_rank = EXCLUDED.search_rank,
    total_time_spent = EXCLUDED.total_time_spent,
    page_view_count = EXCLUDED.page_view_count,
    time_score = EXCLUDED.time_score,
    time_rank = EXCLUDED.time_rank,
    composite_interest_score = EXCLUDED.composite_interest_score,
    interest_percentile = EXCLUDED.interest_percentile,
    discount_tier = EXCLUDED.discount_tier,
    last_calculated = EXCLUDED.last_calculated;
	`
	
	_, err := s.db.Exec(query)
	if err != nil {
		logging.Log.Channel("admin").Error("ComputeCustomerRankings failed to execute query: %v", err)
		return fmt.Errorf("failed to compute customer rankings: %w", err)
	}
	
	return nil
}
