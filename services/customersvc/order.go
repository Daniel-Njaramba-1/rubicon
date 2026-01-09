package customersvc

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"rubicon/models"
	"rubicon/util/logging"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
)

type OrderService struct {
	db *sqlx.DB
}

func NewOrderService(db *sqlx.DB) *OrderService {
	return &OrderService{db: db}
}

func (s *OrderService) GetCart(userID int) (*models.Cart, error) {
	query := `
		SELECT 
			ci.id, ci.customer_id, ci.product_id, ci.quantity, ci.is_processed, ci.added_at, ci.updated_at,
			p.name as product_name,
			(SELECT image_url FROM product_images WHERE product_id = p.id LIMIT 1) as product_image,
			pp.base_price as product_base_price,
			s.quantity as product_stock,
			CASE WHEN best_discount.id IS NOT NULL THEN TRUE ELSE FALSE END as has_discount,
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
		FROM cart_items ci
		JOIN products p ON ci.product_id = p.id
		LEFT JOIN product_pricing pp ON p.id = pp.product_id
		LEFT JOIN stocks s ON p.id = s.product_id
		LEFT JOIN LATERAL (
			SELECT d.id, d.discount_type, d.discount_percentage, d.expires_at
			FROM discounts d
			WHERE d.product_id = p.id
				AND (d.customer_id IS NULL OR d.customer_id = $1)
				AND d.is_active = TRUE
				AND (d.expires_at IS NULL OR d.expires_at > NOW())
			ORDER BY
				(d.customer_id = $1) DESC,     -- Customer-specific first
				d.discount_percentage DESC,    -- Highest discount
				d.expires_at ASC NULLS LAST   -- Soonest to expire
			LIMIT 1
		) best_discount ON TRUE
		WHERE ci.customer_id = $1 AND ci.is_processed = false
		ORDER BY ci.added_at ASC
	`

	var items []models.CartItem
	err := s.db.Select(&items, query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get cart items: %w", err)
	}

	// Calculate item totals and cart summary
	var subtotalBeforeDiscount, totalDiscountAmount float64
	itemCount := 0

	for i := range items {
		item := &items[i]
		if item.ProductBasePrice != nil {
			originalPrice := *item.ProductBasePrice * float64(item.Quantity)
			finalPrice := originalPrice

			if item.HasDiscount && item.DiscountedPrice != nil {
				finalPrice = *item.DiscountedPrice * float64(item.Quantity)
				totalDiscountAmount += originalPrice - finalPrice
			}

			item.ItemTotal = finalPrice
			subtotalBeforeDiscount += originalPrice
			itemCount += item.Quantity
		}
	}

	// Get available bundles for cart items
	bundles, err := s.getAvailableBundles(items)
	if err != nil {
		return nil, fmt.Errorf("failed to get available bundles: %w", err)
	}

	cart := &models.Cart{
		CustomerID:             userID,
		Items:                  items,
		AvailableBundles:      bundles,
		SubtotalBeforeDiscount: subtotalBeforeDiscount,
		TotalDiscountAmount:    totalDiscountAmount,
		TotalAmount:           subtotalBeforeDiscount - totalDiscountAmount,
		ItemCount:             itemCount,
		HasDiscounts:          totalDiscountAmount > 0,
	}

	return cart, nil
}

func (s *OrderService) getAvailableBundles(cartItems []models.CartItem) ([]models.CartBundle, error) {
	if len(cartItems) == 0 {
		return []models.CartBundle{}, nil
	}

	// Get product IDs currently in cart
	cartProductIDs := make([]int, len(cartItems))
	cartProductMap := make(map[int]models.CartItem)
	for i, item := range cartItems {
		cartProductIDs[i] = item.ProductID
		cartProductMap[item.ProductID] = item
	}

	// Find bundles that contain products from the cart
	query := `
		SELECT 
			pb.id as bundle_id,
			pb.product_ids,
			pb.discount_percentage,
			d.discount_type,
			pb.expires_at
		FROM product_bundles pb
		JOIN discounts d ON d.bundle_id = pb.id
		WHERE pb.is_active = true 
			AND d.is_active = true
			AND (pb.expires_at IS NULL OR pb.expires_at > CURRENT_TIMESTAMP)
			AND pb.product_ids ?| $1
	`

	rows, err := s.db.Query(query, pq.Array(cartProductIDs))
	if err != nil {
		return nil, fmt.Errorf("failed to query bundles: %w", err)
	}
	defer rows.Close()

	var bundles []models.CartBundle
	for rows.Next() {
		var bundle models.CartBundle
		var productIDsJSON pq.Int64Array
		var expiresAt sql.NullTime

		err := rows.Scan(
			&bundle.BundleID,
			&productIDsJSON,
			&bundle.DiscountPercentage,
			&bundle.DiscountType,
			&expiresAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan bundle: %w", err)
		}

		// Convert int64 array to int array
		bundle.ProductIDs = make([]int, len(productIDsJSON))
		for i, id := range productIDsJSON {
			bundle.ProductIDs[i] = int(id)
		}

		// Get bundle products details
		bundleProducts, originalTotal, err := s.getBundleProducts(bundle.ProductIDs, cartProductMap)
		if err != nil {
			continue // Skip this bundle if we can't get product details
		}

		bundle.Products = bundleProducts
		bundle.OriginalTotal = originalTotal
		bundle.DiscountedTotal = originalTotal * (1 - bundle.DiscountPercentage/100)
		bundle.SavingsAmount = originalTotal - bundle.DiscountedTotal

		// Check if all products in bundle are in cart
		bundle.IsApplicable = true
		for _, productID := range bundle.ProductIDs {
			if _, exists := cartProductMap[productID]; !exists {
				bundle.IsApplicable = false
				break
			}
		}

		bundles = append(bundles, bundle)
	}

	return bundles, nil
}

func (s *OrderService) getBundleProducts(productIDs []int, cartProductMap map[int]models.CartItem) ([]models.CartBundleProduct, float64, error) {
	if len(productIDs) == 0 {
		return []models.CartBundleProduct{}, 0, nil
	}

	query := `
		SELECT 
			p.id as product_id,
			p.name as product_name,
			(SELECT image_url FROM product_images WHERE product_id = p.id LIMIT 1) as image_url,
			pp.base_price
		FROM products p
		LEFT JOIN product_pricing pp ON p.id = pp.product_id
		WHERE p.id = ANY($1)
	`

	rows, err := s.db.Query(query, pq.Array(productIDs))
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get bundle products: %w", err)
	}
	defer rows.Close()

	var products []models.CartBundleProduct
	var originalTotal float64

	for rows.Next() {
		var product models.CartBundleProduct
		err := rows.Scan(
			&product.ProductID,
			&product.ProductName,
			&product.ImageURL,
			&product.BasePrice,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to scan bundle product: %w", err)
		}

		// Check if product is in cart
		if cartItem, exists := cartProductMap[product.ProductID]; exists {
			product.IsInCart = true
			product.CartQuantity = cartItem.Quantity
		}

		if product.BasePrice != nil {
			if product.IsInCart {
				originalTotal += *product.BasePrice * float64(product.CartQuantity)
			} else {
				originalTotal += *product.BasePrice
			}
		}

		products = append(products, product)
	}

	return products, originalTotal, nil
}

func (s *OrderService) AddItemToCart(userID int, productID int, quantity int) error {
	// Check if product exists and is available
	var exists bool
	var isAvailable bool
	err := s.db.QueryRow(`
		SELECT EXISTS(SELECT 1 FROM products WHERE id = $1), 
			   COALESCE((SELECT is_available FROM products WHERE id = $1), false)
	`, productID).Scan(&exists, &isAvailable)
	if err != nil {
		logging.Log.Channel("customer").Error("Failed to check product: %v", err)
		return fmt.Errorf("failed to check product: %w", err)
	}

	if !exists {
		logging.Log.Channel("customer").Error("Product with ID %d does not exist", productID)
		return fmt.Errorf("product with ID %d does not exist", productID)
	}

	if !isAvailable {
		logging.Log.Channel("customer").Error("Product with ID %d is not available", productID)
		return fmt.Errorf("product with ID %d is not available", productID)
	}

	// Check stock availability
	var stockQuantity int
	err = s.db.QueryRow(`SELECT quantity FROM stocks WHERE product_id = $1`, productID).Scan(&stockQuantity)
	if err != nil {
		logging.Log.Channel("customer").Error("Failed to check stock: %v", err)
		return fmt.Errorf("failed to check stock: %w", err)
	}

	// Check if item already exists in cart
	var existingID sql.NullInt64
	var existingQuantity int
	err = s.db.QueryRow(`
		SELECT id, quantity FROM cart_items 
		WHERE customer_id = $1 AND product_id = $2 AND is_processed = false
	`, userID, productID).Scan(&existingID, &existingQuantity)

	if err != nil && err != sql.ErrNoRows {
		logging.Log.Channel("customer").Error("Failed to check existing cart item: %v", err)
		return fmt.Errorf("failed to check existing cart item: %w", err)
	}

	if existingID.Valid {
		// Update existing item
		newQuantity := existingQuantity + quantity
		if newQuantity > stockQuantity {
			logging.Log.Channel("customer").Error("Insufficient stock: requested %d, available %d", newQuantity, stockQuantity)
			return fmt.Errorf("insufficient stock: requested %d, available %d", newQuantity, stockQuantity)
		}

		_, err = s.db.Exec(`
			UPDATE cart_items 
			SET quantity = $1, updated_at = CURRENT_TIMESTAMP 
			WHERE id = $2
		`, newQuantity, existingID.Int64)
		if err != nil {
			logging.Log.Channel("customer").Error("Failed to update cart item: %v", err)
			return fmt.Errorf("failed to update cart item: %w", err)
		}
		logging.Log.Channel("customer").Info("Updated cart item: userID=%d, productID=%d, newQuantity=%d", userID, productID, newQuantity)
	} else {
		// Insert new item
		if quantity > stockQuantity {
			logging.Log.Channel("customer").Error("Insufficient stock: requested %d, available %d", quantity, stockQuantity)
			return fmt.Errorf("insufficient stock: requested %d, available %d", quantity, stockQuantity)
		}

		_, err = s.db.Exec(`
			INSERT INTO cart_items (customer_id, product_id, quantity)
			VALUES ($1, $2, $3)
		`, userID, productID, quantity)
		if err != nil {
			logging.Log.Channel("customer").Error("Failed to add item to cart: %v", err)
			return fmt.Errorf("failed to add item to cart: %w", err)
		}
		logging.Log.Channel("customer").Info("Added new cart item: userID=%d, productID=%d, quantity=%d", userID, productID, quantity)
	}

	return nil
}


func (s *OrderService) AddBundleToCart(userID int, bundleID int) error {
	// Get bundle details
	var productIDsJSON []byte
	var isActive bool
	var expiresAt sql.NullTime

	err := s.db.QueryRow(`
		SELECT product_ids, is_active, expires_at 
		FROM product_bundles 
		WHERE id = $1
	`, bundleID).Scan(&productIDsJSON, &isActive, &expiresAt)
	if err != nil {
		if err == sql.ErrNoRows {
			logging.Log.Channel("customer").Error("bundle not found: %d", bundleID)
			return fmt.Errorf("bundle %d not found", bundleID)
		}
		logging.Log.Channel("customer").Error("failed to get bundle from query: %v", err)
		return fmt.Errorf("failed to get bundle: %w", err)
	}

	// Parse JSONB array
	var productIDs []int
	err = json.Unmarshal(productIDsJSON, &productIDs)
	if err != nil {
		logging.Log.Channel("customer").Error("failed to parse product_ids JSONB: %v", err)
		return fmt.Errorf("failed to parse bundle products: %w", err)
	}

	if !isActive {
		logging.Log.Channel("customer").Error("bundle not active: %d", bundleID)
		return fmt.Errorf("bundle %d is not active", bundleID)
	}

	if expiresAt.Valid && expiresAt.Time.Before(time.Now()) {
		logging.Log.Channel("customer").Error("bundle expired: %d", bundleID)
		return fmt.Errorf("bundle %d has expired", bundleID)
	}

	// Add each product in the bundle to cart
	for _, productID := range productIDs {
		err = s.AddItemToCart(userID, productID, 1)
		if err != nil {
			logging.Log.Channel("customer").Error("failed to add product %d from bundle: %v", productID, err)
			return fmt.Errorf("failed to add product %d from bundle: %w", productID, err)
		}
	}

	return nil
}

func (s *OrderService) RemoveItemFromCart(userID int, cartItemID int) error {
	result, err := s.db.Exec(`
		DELETE FROM cart_items 
		WHERE id = $1 AND customer_id = $2 AND is_processed = false
	`, cartItemID, userID)
	if err != nil {
		return fmt.Errorf("failed to remove item from cart: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("cart item not found or doesn't belong to user")
	}

	return nil
}

func (s *OrderService) RemoveBundleFromCart(userID int, bundleID int) error {
	// Get bundle product IDs
	var productIDs pq.Int64Array
	err := s.db.QueryRow(`
		SELECT product_ids FROM product_bundles WHERE id = $1
	`, bundleID).Scan(&productIDs)
	if err != nil {
		return fmt.Errorf("failed to get bundle products: %w", err)
	}

	// Remove each product from cart
	for _, productID := range productIDs {
		_, err = s.db.Exec(`
			DELETE FROM cart_items 
			WHERE customer_id = $1 AND product_id = $2 AND is_processed = false
		`, userID, int(productID))
		if err != nil {
			return fmt.Errorf("failed to remove product %d from cart: %w", productID, err)
		}
	}

	return nil
}

func (s *OrderService) ClearCart(userID int) error {
	_, err := s.db.Exec(`
		DELETE FROM cart_items 
		WHERE customer_id = $1 AND is_processed = false
	`, userID)
	if err != nil {
		return fmt.Errorf("failed to clear cart: %w", err)
	}

	return nil
}

func (s *OrderService) GenerateOrder(userID int) error {
	tx, err := s.db.Beginx()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	// Check if there is an existing pending order for the user
	var existingOrderID int
	err = tx.Get(&existingOrderID, `
		SELECT id
		FROM orders
		WHERE customer_id = $1 AND status = 'pending'
		ORDER BY created_at DESC
		LIMIT 1
	`, userID)
	if err == nil {
		return fmt.Errorf("there is already a pending order (ID: %d) for this user", existingOrderID)
	} else if err != sql.ErrNoRows {
		return fmt.Errorf("failed to check for existing order: %w", err)
	}

	// Get cart items with pricing
	cartItems := []struct {
		ID                 int     `db:"id"`
		ProductID          int     `db:"product_id"`
		Quantity           int     `db:"quantity"`
		BasePrice          float64 `db:"base_price"`
		DiscountID         sql.NullInt64 `db:"discount_id"`
		DiscountPercentage sql.NullFloat64 `db:"discount_percentage"`
		DiscountAmount     float64 `db:"discount_amount"`
		FinalPrice         float64 `db:"final_price"`
		StockQuantity      int     `db:"stock_quantity"`
	}{}

	err = tx.Select(&cartItems, `
		SELECT 
			ci.id, ci.product_id, ci.quantity,
			pp.base_price,
			d.id as discount_id,
			d.discount_percentage,
			COALESCE(pp.base_price * d.discount_percentage / 100, 0) as discount_amount,
			COALESCE(pp.base_price * (1 - COALESCE(d.discount_percentage, 0)/100), pp.base_price) as final_price,
			s.quantity as stock_quantity
		FROM cart_items ci
		JOIN products p ON ci.product_id = p.id
		JOIN product_pricing pp ON p.id = pp.product_id
		JOIN stocks s ON p.id = s.product_id
		LEFT JOIN discounts d ON p.id = d.product_id 
			AND d.customer_id = ci.customer_id 
			AND d.is_active = true 
			AND (d.expires_at IS NULL OR d.expires_at > CURRENT_TIMESTAMP)
		WHERE ci.customer_id = $1 AND ci.is_processed = false
		ORDER BY ci.product_id
	`, userID)
	if err != nil {
		return fmt.Errorf("failed to get cart items: %w", err)
	}

	if len(cartItems) == 0 {
		return fmt.Errorf("cart is empty")
	}

	// Validate stock availability
	for _, item := range cartItems {
		if item.Quantity > item.StockQuantity {
			return fmt.Errorf("insufficient stock for product %d: requested %d, available %d", 
				item.ProductID, item.Quantity, item.StockQuantity)
		}
	}

	// Get available bundles that match cart items
	type BundleMatch struct {
		BundleID           int     `db:"bundle_id"`
		ProductIDs         []byte  `db:"product_ids"`
		DiscountPercentage float64 `db:"discount_percentage"`
		DiscountID         sql.NullInt64 `db:"discount_id"`
		ExpiresAt          sql.NullTime `db:"expires_at"`
	}

	var availableBundles []BundleMatch
	cartProductIDs := make([]int, len(cartItems))
	for i, item := range cartItems {
		cartProductIDs[i] = item.ProductID
	}

	// Convert cart product IDs to JSONB format for comparison
	cartProductIDsJSON, _ := json.Marshal(cartProductIDs)

	err = tx.Select(&availableBundles, `
		SELECT 
			pb.id as bundle_id,
			pb.product_ids,
			pb.discount_percentage,
			d.id as discount_id,
			pb.expires_at
		FROM product_bundles pb
		LEFT JOIN discounts d ON pb.id = d.bundle_id 
			AND d.is_active = true 
			AND d.discount_type = 'BASKET_AFFINITY'
			AND (d.expires_at IS NULL OR d.expires_at > CURRENT_TIMESTAMP)
		WHERE pb.is_active = true 
			AND (pb.expires_at IS NULL OR pb.expires_at > CURRENT_TIMESTAMP)
			AND pb.product_ids <@ $1::jsonb  -- All bundle products are in cart
		ORDER BY pb.discount_percentage DESC
	`, string(cartProductIDsJSON))
	if err != nil {
		return fmt.Errorf("failed to get available bundles: %w", err)
	}

	// Process bundles and determine which products to include in bundles vs individual items
	bundlesToProcess := []struct {
		Bundle     BundleMatch
		ProductIDs []int
		Items      []struct {
			ID                 int
			ProductID          int
			Quantity           int
			BasePrice          float64
			StockQuantity      int
		}
		OriginalTotal float64
		DiscountAmount float64
		FinalTotal     float64
	}{}

	usedProductIDs := make(map[int]bool)

	// Process each available bundle
	for _, bundle := range availableBundles {
		var bundleProductIDs []int
		if err := json.Unmarshal(bundle.ProductIDs, &bundleProductIDs); err != nil {
			continue // Skip invalid bundle
		}

		// Check if all bundle products are available and not already used
		canUseBundle := true
		var bundleItems []struct {
			ID                 int
			ProductID          int
			Quantity           int
			BasePrice          float64
			StockQuantity      int
		}

		for _, productID := range bundleProductIDs {
			if usedProductIDs[productID] {
				canUseBundle = false
				break
			}

			// Find the cart item for this product
			found := false
			for _, cartItem := range cartItems {
				if cartItem.ProductID == productID {
					bundleItems = append(bundleItems, struct {
						ID                 int
						ProductID          int
						Quantity           int
						BasePrice          float64
						StockQuantity      int
					}{
						ID:            cartItem.ID,
						ProductID:     cartItem.ProductID,
						Quantity:      cartItem.Quantity,
						BasePrice:     cartItem.BasePrice,
						StockQuantity: cartItem.StockQuantity,
					})
					found = true
					break
				}
			}

			if !found {
				canUseBundle = false
				break
			}
		}

		if canUseBundle && len(bundleItems) > 0 {
			// Calculate bundle totals
			var originalTotal float64
			for _, item := range bundleItems {
				originalTotal += item.BasePrice * float64(item.Quantity)
			}

			discountAmount := originalTotal * bundle.DiscountPercentage / 100
			finalTotal := originalTotal - discountAmount

			bundlesToProcess = append(bundlesToProcess, struct {
				Bundle     BundleMatch
				ProductIDs []int
				Items      []struct {
					ID                 int
					ProductID          int
					Quantity           int
					BasePrice          float64
					StockQuantity      int
				}
				OriginalTotal  float64
				DiscountAmount float64
				FinalTotal     float64
			}{
				Bundle:         bundle,
				ProductIDs:     bundleProductIDs,
				Items:          bundleItems,
				OriginalTotal:  originalTotal,
				DiscountAmount: discountAmount,
				FinalTotal:     finalTotal,
			})

			// Mark these products as used
			for _, productID := range bundleProductIDs {
				usedProductIDs[productID] = true
			}
		}
	}

	// Calculate order totals
	var subtotalBeforeDiscount, totalDiscountAmount float64

	// Add bundle totals
	for _, bundle := range bundlesToProcess {
		subtotalBeforeDiscount += bundle.OriginalTotal
		totalDiscountAmount += bundle.DiscountAmount
	}

	// Add individual item totals (not in bundles)
	var individualItems []struct {
		ID                 int
		ProductID          int
		Quantity           int
		BasePrice          float64
		DiscountID         sql.NullInt64
		DiscountAmount     float64
		FinalPrice         float64
		StockQuantity      int
	}

	for _, item := range cartItems {
		if !usedProductIDs[item.ProductID] {
			originalTotal := item.BasePrice * float64(item.Quantity)
			finalTotal := item.FinalPrice * float64(item.Quantity)
			
			subtotalBeforeDiscount += originalTotal
			totalDiscountAmount += originalTotal - finalTotal

			individualItems = append(individualItems, struct {
				ID                 int
				ProductID          int
				Quantity           int
				BasePrice          float64
				DiscountID         sql.NullInt64
				DiscountAmount     float64
				FinalPrice         float64
				StockQuantity      int
			}{
				ID:             item.ID,
				ProductID:      item.ProductID,
				Quantity:       item.Quantity,
				BasePrice:      item.BasePrice,
				DiscountID:     item.DiscountID,
				DiscountAmount: item.DiscountAmount,
				FinalPrice:     item.FinalPrice,
				StockQuantity:  item.StockQuantity,
			})
		}
	}

	totalAmount := subtotalBeforeDiscount - totalDiscountAmount

	// Create order
	var orderID int
	err = tx.QueryRow(`
		INSERT INTO orders (customer_id, subtotal_before_discount, total_discount_amount, total_amount)
		VALUES ($1, $2, $3, $4) RETURNING id
	`, userID, subtotalBeforeDiscount, totalDiscountAmount, totalAmount).Scan(&orderID)
	if err != nil {
		return fmt.Errorf("failed to create order: %w", err)
	}

	// Create individual order items
	for _, item := range individualItems {
		unitPrice := item.FinalPrice
		lineTotal := unitPrice * float64(item.Quantity)
		
		_, err = tx.Exec(`
			INSERT INTO order_items (
				order_id, product_id, quantity, unit_price, original_unit_price,
				discount_id, discount_amount, line_total
			) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		`, orderID, item.ProductID, item.Quantity, unitPrice, item.BasePrice,
		   item.DiscountID, item.DiscountAmount, lineTotal)
		if err != nil {
			return fmt.Errorf("failed to create order item: %w", err)
		}

		// Update stock
		_, err = tx.Exec(`
			UPDATE stocks 
			SET quantity = quantity - $1, updated_at = CURRENT_TIMESTAMP 
			WHERE product_id = $2
		`, item.Quantity, item.ProductID)
		if err != nil {
			return fmt.Errorf("failed to update stock: %w", err)
		}

		// Log stock change
		_, err = tx.Exec(`
			INSERT INTO stock_changes (product_id, action, quantity_change, quantity_after)
			VALUES ($1, 'decrement', $2, (SELECT quantity FROM stocks WHERE product_id = $1))
		`, item.ProductID, item.Quantity)
		if err != nil {
			return fmt.Errorf("failed to log stock change: %w", err)
		}
	}

	// Create bundle orders
	for _, bundle := range bundlesToProcess {
		// Create order bundle
		var orderBundleID int
		err = tx.QueryRow(`
			INSERT INTO order_bundles (
				order_id, bundle_id, discount_id, bundle_original_total,
				bundle_discount_amount, bundle_final_total
			) VALUES ($1, $2, $3, $4, $5, $6) RETURNING id
		`, orderID, bundle.Bundle.BundleID, bundle.Bundle.DiscountID,
		   bundle.OriginalTotal, bundle.DiscountAmount, bundle.FinalTotal).Scan(&orderBundleID)
		if err != nil {
			return fmt.Errorf("failed to create order bundle: %w", err)
		}

		// Create order bundle products
		for _, item := range bundle.Items {
			lineTotal := item.BasePrice * float64(item.Quantity)
			
			_, err = tx.Exec(`
				INSERT INTO order_bundle_products (
					order_bundle_id, product_id, quantity, unit_price, line_total
				) VALUES ($1, $2, $3, $4, $5)
			`, orderBundleID, item.ProductID, item.Quantity, item.BasePrice, lineTotal)
			if err != nil {
				return fmt.Errorf("failed to create order bundle product: %w", err)
			}

			// Update stock
			_, err = tx.Exec(`
				UPDATE stocks 
				SET quantity = quantity - $1, updated_at = CURRENT_TIMESTAMP 
				WHERE product_id = $2
			`, item.Quantity, item.ProductID)
			if err != nil {
				return fmt.Errorf("failed to update stock: %w", err)
			}

			// Log stock change
			_, err = tx.Exec(`
				INSERT INTO stock_changes (product_id, action, quantity_change, quantity_after)
				VALUES ($1, 'decrement', $2, (SELECT quantity FROM stocks WHERE product_id = $1))
			`, item.ProductID, item.Quantity)
			if err != nil {
				return fmt.Errorf("failed to log stock change: %w", err)
			}
		}
	}

	// Mark cart items as processed
	_, err = tx.Exec(`
		UPDATE cart_items 
		SET is_processed = true, updated_at = CURRENT_TIMESTAMP 
		WHERE customer_id = $1 AND is_processed = false
	`, userID)
	if err != nil {
		return fmt.Errorf("failed to mark cart items as processed: %w", err)
	}

	if err = tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

func (s *OrderService) GetOrder(userID int) (*models.Order, error) {
	// Get the latest incomplete (pending) order for the user
	var order models.Order
	err := s.db.Get(&order, `
		SELECT 
			o.id, o.customer_id, o.status, o.subtotal_before_discount,
			o.total_discount_amount, o.total_amount, o.created_at, o.updated_at,
			c.email as customer_email,
			COALESCE(cp.firstname || ' ' || cp.lastname, c.username) as customer_name
		FROM orders o
		JOIN customers c ON o.customer_id = c.id
		LEFT JOIN customer_profiles cp ON c.id = cp.customer_id
		WHERE o.status = 'pending' AND o.customer_id = $1
		ORDER BY o.created_at DESC
		LIMIT 1
	`, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get latest incomplete order: %w", err)
	}

	// Get order items
	err = s.db.Select(&order.SingleItems, `
		SELECT 
			oi.id, oi.order_id, oi.product_id, oi.quantity, oi.unit_price,
			oi.original_unit_price, oi.discount_id, oi.discount_amount, oi.line_total,
			oi.created_at,
			p.name as product_name,
			(SELECT image_url FROM product_images WHERE product_id = p.id LIMIT 1) as product_image,
			d.discount_type,
			CASE 
				WHEN d.discount_type = 'CUSTOMER_RANKING' THEN 'High Interest Discount'
				WHEN d.discount_type = 'PURCHASE_FREQUENCY' THEN 'Loyalty Discount'
				WHEN d.discount_type = 'CLEARANCE' THEN 'Clearance Sale'
				WHEN d.discount_type = 'FAST_VELOCITY' THEN 'Popular Item Discount'
				ELSE NULL
			END as discount_reason
		FROM order_items oi
		JOIN products p ON oi.product_id = p.id
		LEFT JOIN discounts d ON oi.discount_id = d.id
		WHERE oi.order_id = $1
		ORDER BY oi.created_at ASC
	`, order.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to get order items: %w", err)
	}

	// Get bundle items
	err = s.db.Select(&order.BundleItems, `
		SELECT 
			ob.id, ob.order_id, ob.bundle_id, ob.discount_id,
			ob.bundle_original_total, ob.bundle_discount_amount, ob.bundle_final_total,
			ob.created_at
		FROM order_bundles ob
		WHERE ob.order_id = $1
		ORDER BY ob.created_at ASC
	`, order.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to get order bundles: %w", err)
	}

	// Get bundle products for each bundle
	for i := range order.BundleItems {
		err = s.db.Select(&order.BundleItems[i].Products, `
			SELECT 
				obp.id, obp.order_bundle_id, obp.product_id, obp.quantity,
				obp.unit_price, obp.line_total, obp.created_at
			FROM order_bundle_products obp
			WHERE obp.order_bundle_id = $1
		`, order.BundleItems[i].ID)
		if err != nil {
			return nil, fmt.Errorf("failed to get bundle products: %w", err)
		}
	}

	// Calculate summary metrics
	order.TotalItemsCount = 0
	for _, item := range order.SingleItems {
		order.TotalItemsCount += item.Quantity
	}
	for _, bundle := range order.BundleItems {
		for _, product := range bundle.Products {
			order.TotalItemsCount += product.Quantity
		}
	}

	order.TotalSavings = order.TotalDiscountAmount

	return &order, nil
}

func (s *OrderService) Pay(userID int, paymentMethod string, transactionID string) error {
	tx, err := s.db.Beginx()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	// Get the latest incomplete (pending) order for the user
	var order struct {
		ID         int     `db:"id"`
		CustomerID int     `db:"customer_id"`
		Status     string  `db:"status"`
		TotalAmount float64 `db:"total_amount"`
	}
	err = tx.Get(&order, `
		SELECT 
			o.id, o.customer_id, o.status, o.total_amount
		FROM orders o
		WHERE o.status = 'pending' AND o.customer_id = $1
		ORDER BY o.created_at DESC
		LIMIT 1
	`, userID)
	if err != nil {
		return fmt.Errorf("failed to get latest incomplete order: %w", err)
	}

	if order.CustomerID != userID {
		return fmt.Errorf("order does not belong to user")
	}

	if order.Status != "pending" {
		return fmt.Errorf("order is not pending: current status is %s", order.Status)
	}

	// Validate payment method against allowed values
	allowedMethods := map[string]bool{
		"credit_card":   true,
		"paypal":        true,
		"bank_transfer": true,
		"cash":          true,
		"mobile_money":  true, 
	}
	if !allowedMethods[paymentMethod] {
		return fmt.Errorf("invalid payment method: %s", paymentMethod)
	}

	// Create payment record
	var paymentID int
	err = tx.QueryRow(`
		INSERT INTO payments (order_id, payment_method, amount, status, transaction_id)
		VALUES ($1, $2, $3, 'completed', $4) RETURNING id
	`, order.ID, paymentMethod, order.TotalAmount, sql.NullString{String: transactionID, Valid: transactionID != ""}).Scan(&paymentID)
	if err != nil {
		return fmt.Errorf("failed to create payment: %w", err)
	}

	// Update order status
	_, err = tx.Exec(`
		UPDATE orders 
		SET status = 'completed', updated_at = CURRENT_TIMESTAMP 
		WHERE id = $1
	`, order.ID)
	if err != nil {
		return fmt.Errorf("failed to update order status: %w", err)
	}

	// Create sales records from BUNDLE items first (higher priority discounts)
	_, err = tx.Exec(`
		INSERT INTO sales (
			order_id, product_id, sale_type, quantity, unit_price,
			discount_applied, discount_amount, final_unit_price, line_total,
			bundle_id, bundle_discount_percentage
		)
		SELECT 
			ob.order_id, 
			obp.product_id, 
			'bundle', 
			obp.quantity, 
			obp.unit_price,
			true, 
			-- Calculate proportional discount for each product in the bundle
			ROUND((obp.line_total * ob.bundle_discount_amount / ob.bundle_original_total), 2) as discount_amount,
			ROUND((obp.line_total * (1 - ob.bundle_discount_amount / ob.bundle_original_total)), 2) as final_unit_price,
			ROUND((obp.line_total * (1 - ob.bundle_discount_amount / ob.bundle_original_total)), 2) as line_total_after_discount,
			ob.bundle_id,
			ROUND((ob.bundle_discount_amount / ob.bundle_original_total * 100), 2) as bundle_discount_percentage
		FROM order_bundles ob
		JOIN order_bundle_products obp ON ob.id = obp.order_bundle_id
		JOIN product_bundles pb ON ob.bundle_id = pb.id
		WHERE ob.order_id = $1
		ORDER BY ob.bundle_discount_amount DESC -- Prioritize higher discount bundles
	`, order.ID)
	if err != nil {
		return fmt.Errorf("failed to create bundle sales records: %w", err)
	}

	// Create sales records from INDIVIDUAL items (lower priority discounts)
	_, err = tx.Exec(`
		INSERT INTO sales (
			order_id, product_id, sale_type, quantity, unit_price,
			discount_applied, discount_amount, final_unit_price, line_total
		)
		SELECT 
			oi.order_id, 
			oi.product_id, 
			'single', 
			oi.quantity, 
			oi.original_unit_price,
			(oi.discount_id IS NOT NULL AND oi.discount_amount > 0), 
			COALESCE(oi.discount_amount, 0), 
			oi.unit_price, 
			oi.line_total
		FROM order_items oi
		WHERE oi.order_id = $1
		ORDER BY oi.discount_amount DESC -- Prioritize higher individual discounts
	`, order.ID)
	if err != nil {
		return fmt.Errorf("failed to create individual sales records: %w", err)
	}

	// Track discount usage for BUNDLE items (higher priority)
	_, err = tx.Exec(`
		INSERT INTO discount_usages (
			discount_id, customer_id, order_id, usage_type, 
			order_bundle_id, discount_amount, products_count
		)
		SELECT 
			ob.discount_id, 
			$1, 
			ob.order_id, 
			'bundle', 
			ob.id, 
			ob.bundle_discount_amount,
			(SELECT COUNT(*) FROM order_bundle_products WHERE order_bundle_id = ob.id)
		FROM order_bundles ob
		WHERE ob.order_id = $2 
			AND ob.discount_id IS NOT NULL 
			AND ob.bundle_discount_amount > 0
		ORDER BY ob.bundle_discount_amount DESC
	`, userID, order.ID)
	if err != nil {
		return fmt.Errorf("failed to track discount usage for bundles: %w", err)
	}

	// Track discount usage for INDIVIDUAL items (lower priority)
	_, err = tx.Exec(`
		INSERT INTO discount_usages (
			discount_id, customer_id, order_id, usage_type, 
			order_item_id, discount_amount, products_count
		)
		SELECT 
			oi.discount_id, 
			$1, 
			oi.order_id, 
			'single', 
			oi.id, 
			oi.discount_amount,
			1
		FROM order_items oi
		WHERE oi.order_id = $2 
			AND oi.discount_id IS NOT NULL 
			AND oi.discount_amount > 0
		ORDER BY oi.discount_amount DESC
	`, userID, order.ID)
	if err != nil {
		return fmt.Errorf("failed to track discount usage for individual items: %w", err)
	}

	// Update customer purchase frequency for ALL products (both bundle and individual)
	_, err = tx.Exec(`
		WITH product_purchases AS (
			-- From bundle purchases
			SELECT obp.product_id, obp.quantity
			FROM order_bundles ob
			JOIN order_bundle_products obp ON ob.id = obp.order_bundle_id
			WHERE ob.order_id = $2
			
			UNION ALL
			
			-- From individual purchases
			SELECT oi.product_id, oi.quantity
			FROM order_items oi
			WHERE oi.order_id = $2
		)
		INSERT INTO customer_purchase_frequency (
			customer_id, product_id, purchase_count, 
			first_purchase_at, last_purchase_at
		)
		SELECT 
			$1, pp.product_id, pp.quantity, 
			CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
		FROM product_purchases pp
		ON CONFLICT (customer_id, product_id) 
		DO UPDATE SET 
			purchase_count = customer_purchase_frequency.purchase_count + EXCLUDED.purchase_count,
			last_purchase_at = CURRENT_TIMESTAMP,
			updated_at = CURRENT_TIMESTAMP
	`, userID, order.ID)
	if err != nil {
		return fmt.Errorf("failed to update purchase frequency: %w", err)
	}

	// Optional: Create summary of savings for customer notification
	var savingsSummary struct {
		BundleSavings     sql.NullFloat64 `db:"bundle_savings"`
		IndividualSavings sql.NullFloat64 `db:"individual_savings"`
		TotalSavings      sql.NullFloat64 `db:"total_savings"`
		BundleCount       int             `db:"bundle_count"`
	}
	
	err = tx.Get(&savingsSummary, `
		SELECT 
			COALESCE(SUM(CASE WHEN s.sale_type = 'bundle' THEN s.discount_amount END), 0) as bundle_savings,
			COALESCE(SUM(CASE WHEN s.sale_type = 'single' THEN s.discount_amount END), 0) as individual_savings,
			COALESCE(SUM(s.discount_amount), 0) as total_savings,
			COUNT(DISTINCT CASE WHEN s.sale_type = 'bundle' THEN s.bundle_id END) as bundle_count
		FROM sales s
		WHERE s.order_id = $1
	`, order.ID)
	if err != nil {
		// Log but don't fail the transaction for summary
		logging.Log.Channel("customer").Error("failed to calculate savings summary: %v", err)
	} else {
		// Log successful savings application
		logging.Log.Channel("customer").Info(
			"Order %d completed with bundle priority: Bundle savings: $%.2f (%d bundles), Individual savings: $%.2f, Total savings: $%.2f",
			order.ID, 
			savingsSummary.BundleSavings.Float64, 
			savingsSummary.BundleCount,
			savingsSummary.IndividualSavings.Float64, 
			savingsSummary.TotalSavings.Float64,
		)
	}

	if err = tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

// Helper function to get discount priority information for an order
func (s *OrderService) GetOrderDiscountSummary(orderID int) (*struct {
	BundleDiscounts     []models.BundleDiscountInfo     `json:"bundle_discounts"`
	IndividualDiscounts []models.IndividualDiscountInfo `json:"individual_discounts"`
	TotalSavings        float64                  `json:"total_savings"`
}, error) {

	var bundleDiscounts []models.BundleDiscountInfo
	err := s.db.Select(&bundleDiscounts, `
		SELECT 
			ob.bundle_id,
			COUNT(obp.id) as product_count,
			ob.bundle_original_total as original_total,
			ob.bundle_discount_amount as discount_amount,
			ROUND((ob.bundle_discount_amount / ob.bundle_original_total * 100), 2) as discount_percentage,
			ob.bundle_final_total as final_total
		FROM order_bundles ob
		LEFT JOIN order_bundle_products obp ON ob.id = obp.order_bundle_id
		WHERE ob.order_id = $1
		GROUP BY ob.id, ob.bundle_id, ob.bundle_original_total, ob.bundle_discount_amount, ob.bundle_final_total
		ORDER BY ob.bundle_discount_amount DESC
	`, orderID)
	if err != nil {
		return nil, fmt.Errorf("failed to get bundle discount summary: %w", err)
	}

	var individualDiscounts []models.IndividualDiscountInfo
	err = s.db.Select(&individualDiscounts, `
		SELECT 
			oi.product_id,
			p.name as product_name,
			oi.original_unit_price * oi.quantity as original_price,
			oi.discount_amount,
			oi.unit_price * oi.quantity as final_price
		FROM order_items oi
		JOIN products p ON oi.product_id = p.id
		WHERE oi.order_id = $1 AND oi.discount_amount > 0
		ORDER BY oi.discount_amount DESC
	`, orderID)
	if err != nil {
		return nil, fmt.Errorf("failed to get individual discount summary: %w", err)
	}

	var totalSavings float64
	err = s.db.Get(&totalSavings, `
		SELECT COALESCE(SUM(discount_amount), 0) 
		FROM sales 
		WHERE order_id = $1
	`, orderID)
	if err != nil {
		return nil, fmt.Errorf("failed to get total savings: %w", err)
	}

	return &struct {
		BundleDiscounts     []models.BundleDiscountInfo     `json:"bundle_discounts"`
		IndividualDiscounts []models.IndividualDiscountInfo `json:"individual_discounts"`
		TotalSavings        float64                  `json:"total_savings"`
	}{
		BundleDiscounts:     bundleDiscounts,
		IndividualDiscounts: individualDiscounts,
		TotalSavings:        totalSavings,
	}, nil
}

// GetReceipts returns all orders for a customer (receipt history)
func (s *OrderService) GetReceipts(userID int, limit int, offset int) ([]models.Order, error) {
	if limit <= 0 {
		limit = 20
	}

	var orders []models.Order
	err := s.db.Select(&orders, `
		SELECT 
			o.id, o.customer_id, o.status, o.subtotal_before_discount,
			o.total_discount_amount, o.total_amount, o.created_at, o.updated_at,
			c.email as customer_email, cp.address as customer_address,
			COALESCE(cp.firstname || ' ' || cp.lastname, c.username) as customer_name
		FROM orders o
		JOIN customers c ON o.customer_id = c.id
		LEFT JOIN customer_profiles cp ON c.id = cp.customer_id
		WHERE o.customer_id = $1
		ORDER BY o.created_at DESC
		LIMIT $2 OFFSET $3
	`, userID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to get receipts: %w", err)
	}

	// For each order, get basic summary (item count and savings)
	for i := range orders {
		order := &orders[i]
		// Get item count
		err = s.db.QueryRow(`
			SELECT 
				COALESCE(SUM(oi.quantity), 0) + COALESCE(SUM(obp.quantity), 0) as total_items
			FROM orders o
			LEFT JOIN order_items oi ON o.id = oi.order_id
			LEFT JOIN order_bundles ob ON o.id = ob.order_id
			LEFT JOIN order_bundle_products obp ON ob.id = obp.order_bundle_id
			WHERE o.id = $1
		`, order.ID).Scan(&order.TotalItemsCount)
		if err != nil {
			return nil, fmt.Errorf("failed to get item count for order %d: %w", order.ID, err)
		}
		order.TotalSavings = order.TotalDiscountAmount
	}

	return orders, nil
}

// UpdateCustomerPurchaseFrequency updates purchase frequency data when a customer completes a sale
func (s *OrderService) UpdateCustomerPurchaseFrequency(customerID, productID int) error {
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
			$1 as customer_id,
			$2 as product_id,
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
		WHERE o.customer_id = $1 
		  AND oi.product_id = $2 
		  AND o.status = 'completed'
		ON CONFLICT (customer_id, product_id)
		DO UPDATE SET
			purchase_count = EXCLUDED.purchase_count,
			last_purchase_at = EXCLUDED.last_purchase_at,
			average_days_between_purchases = EXCLUDED.average_days_between_purchases,
			updated_at = EXCLUDED.updated_at
	`
	
	_, err := s.db.Exec(query, customerID, productID)
	if err != nil {
		return fmt.Errorf("failed to update purchase frequency: %w", err)
	}
	
	return nil
}

// discount analytics