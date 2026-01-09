-- +goose Up
-- +goose StatementBegin

-- Core product catalog
CREATE TABLE IF NOT EXISTS brands (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL UNIQUE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS categories (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL UNIQUE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS products (
    id SERIAL PRIMARY KEY,
    category_id INTEGER NOT NULL REFERENCES categories(id) ON DELETE RESTRICT,
    brand_id INTEGER NOT NULL REFERENCES brands(id) ON DELETE RESTRICT,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    is_available BOOLEAN DEFAULT FALSE,
    attributes JSONB DEFAULT '{}',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS product_images (
    id SERIAL PRIMARY KEY,
    product_id INTEGER NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    image_url TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS product_pricing (
    id SERIAL PRIMARY KEY,
    product_id INTEGER NOT NULL UNIQUE REFERENCES products(id) ON DELETE CASCADE,
    base_price NUMERIC(10, 2) CHECK (base_price >= 0),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS product_metrics (
    id SERIAL PRIMARY KEY,
    product_id INTEGER NOT NULL UNIQUE REFERENCES products(id) ON DELETE CASCADE,
    average_rating NUMERIC(3, 2) DEFAULT 0,
    review_count INTEGER DEFAULT 0,
    total_sales_count INTEGER DEFAULT 0,
    total_revenue NUMERIC(12, 2) DEFAULT 0,
    sales_velocity_7d NUMERIC(10, 2) DEFAULT 0,
    sales_velocity_30d NUMERIC(10, 2) DEFAULT 0,
    category_rank INTEGER,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS stocks (
    id SERIAL PRIMARY KEY,
    product_id INTEGER NOT NULL UNIQUE REFERENCES products(id) ON DELETE CASCADE,
    quantity INTEGER NOT NULL DEFAULT 0 CHECK (quantity >= 0),
    last_restocked_at TIMESTAMP WITH TIME ZONE,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS stock_changes (
    id SERIAL PRIMARY KEY,
    product_id INTEGER NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    action VARCHAR NOT NULL CHECK (action IN ('increment', 'decrement')),
    quantity_change INTEGER NOT NULL,
    quantity_after INTEGER,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- serp data -> price recommendation -> product pricing
CREATE TABLE IF NOT EXISTS price_recommendations (
    id SERIAL PRIMARY KEY,
    product_id INTEGER NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    median_price NUMERIC(10, 2) CHECK (median_price >= 0),
    min_price NUMERIC(10, 2) CHECK (min_price >= 0),
    max_price NUMERIC(10, 2) CHECK (max_price >= min_price),
    weighted_average NUMERIC(10,2),
    price_count INTEGER,
    average_confidence NUMERIC(10,2),
    high_confidence_count NUMERIC(10,2),
    calculation_method TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS serp_results (
    id SERIAL PRIMARY KEY,
    product_id INTEGER NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    price_recommendation_id INTEGER NOT NULL REFERENCES price_recommendations(id) ON DELETE CASCADE,
    title TEXT,
    snippet TEXT,
    link TEXT,
    source TEXT,
    extracted_price NUMERIC(10,2),
    price_confidence NUMERIC(10,2),
    search_query TEXT,
    scraped_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- User management
CREATE TABLE IF NOT EXISTS admins (
    id SERIAL PRIMARY KEY,
    username VARCHAR(255) NOT NULL UNIQUE,
    email VARCHAR(255) NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    email_verified_at TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS customers (
    id SERIAL PRIMARY KEY,
    username VARCHAR(255) NOT NULL UNIQUE,
    email VARCHAR(255) NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    email_verified_at TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS customer_profiles (
    id SERIAL PRIMARY KEY,
    customer_id INTEGER NOT NULL UNIQUE REFERENCES customers(id) ON DELETE CASCADE,
    firstname VARCHAR(255),
    lastname VARCHAR(255),
    phone VARCHAR(20),
    address TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS reviews (
    id SERIAL PRIMARY KEY,
    customer_id INTEGER NOT NULL REFERENCES customers(id) ON DELETE CASCADE,
    product_id INTEGER NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    rating NUMERIC(3, 2) NOT NULL CHECK (rating >= 0 AND rating <= 5),
    comment TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (customer_id, product_id)
);

CREATE TABLE IF NOT EXISTS wishlist_items (
    id SERIAL PRIMARY KEY,
    customer_id INTEGER NOT NULL REFERENCES customers(id) ON DELETE CASCADE,
    product_id INTEGER NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (customer_id, product_id)
);

-- Customer behaviour
CREATE TABLE IF NOT EXISTS customer_page_views (
    id SERIAL PRIMARY KEY,
    customer_id INTEGER NOT NULL REFERENCES customers(id) ON DELETE CASCADE,
    product_id INTEGER NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    images_viewed_count INTEGER DEFAULT 0, 
    bounce_rate BOOLEAN DEFAULT FALSE,
    time_spent_on_reviews INTEGER,
    time_spent_on_images INTEGER,
    total_time_spent_on_product_page INTEGER,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (customer_id, product_id)
);

-- will use arguments to tract search query and thus when to upsert
CREATE TABLE IF NOT EXISTS customer_search_queries (
    id SERIAL PRIMARY KEY,
    customer_id INTEGER REFERENCES customers(id) ON DELETE CASCADE,
    query TEXT NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS customer_search_clicks (
    id SERIAL PRIMARY KEY,
    customer_id INTEGER NOT NULL REFERENCES customers(id) ON DELETE CASCADE,
    search_id INTEGER NOT NULL REFERENCES customer_search_queries(id) ON DELETE CASCADE,
    product_id INTEGER NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(customer_id, search_id, product_id)
);

-- Purchase frequency tracking - generate discounts for highly frequently purchased products
CREATE TABLE IF NOT EXISTS customer_purchase_frequency (
    id SERIAL PRIMARY KEY,
    customer_id INTEGER NOT NULL REFERENCES customers(id) ON DELETE CASCADE,
    product_id INTEGER NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    purchase_count INTEGER DEFAULT 0,
    first_purchase_at TIMESTAMP WITH TIME ZONE,
    last_purchase_at TIMESTAMP WITH TIME ZONE,
    average_days_between_purchases NUMERIC(10, 2),
    frequency_score NUMERIC(10,2),
    frequency_rank INTEGER,
    frequency_rank_percentile NUMERIC(5, 4), 
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(customer_id, product_id)
);

-- use wishlists, customer search queries, customer page views to rank customer interest of a product - a customer * product matrix
-- generate discounts to encourage customer to purchase a product
CREATE TABLE IF NOT EXISTS customer_rankings (
    id SERIAL PRIMARY KEY,
    customer_id INTEGER NOT NULL REFERENCES customers(id) ON DELETE CASCADE,
    product_id INTEGER NOT NULL REFERENCES products(id) ON DELETE CASCADE,

    -- Wishlist engagement metrics
    wishlist_duration_days INTEGER DEFAULT 0, -- How long item has been in wishlist
    wishlist_views INTEGER DEFAULT 0, -- Times they viewed product while in wishlist
    wishlist_score NUMERIC(10,2) DEFAULT 0,
    wishlist_rank INTEGER,

    -- Search interest metrics
    search_frequency INTEGER DEFAULT 0, -- How many times they searched for this product
    search_recency INTEGER DEFAULT 0,   -- Days since last search (lower = more recent)
    search_score NUMERIC(10,2) DEFAULT 0,
    search_rank INTEGER,

    -- Page engagement metrics
    total_time_spent INTEGER DEFAULT 0, -- Total seconds spent on product pages
    page_view_count INTEGER DEFAULT 0,
    time_score NUMERIC(10,2) DEFAULT 0,
    time_rank INTEGER,

    -- Combined metrics
    composite_interest_score NUMERIC(10,2) DEFAULT 0, -- Weighted combination
    interest_percentile INTEGER,
    discount_tier VARCHAR(20) DEFAULT 'none', -- 'high', 'medium', 'low', 'none'

    last_calculated TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(customer_id, product_id)
);

-- Market basket analysis  - affinity of products from FPGrowth / Apriori
CREATE TABLE IF NOT EXISTS basket_affinity (
    id SERIAL PRIMARY KEY,
    product_ids JSONB NOT NULL, -- Array of product IDs, e.g. [1,2,3,4]
    support NUMERIC(5,4) NOT NULL CHECK (support BETWEEN 0 AND 1),
    confidence NUMERIC(5,4) NOT NULL CHECK (confidence BETWEEN 0 AND 1),
    lift NUMERIC(8,4), -- better association rules
    transaction_count INTEGER,
    last_calculated TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- discounts offered on bundles made from basket affinity analysis
CREATE TABLE IF NOT EXISTS product_bundles (
    id SERIAL PRIMARY KEY,
    product_ids JSONB NOT NULL, -- Array of product IDs in bundle
    affinity_rule_id INTEGER,
    discount_percentage NUMERIC(5,2) NOT NULL CHECK (discount_percentage BETWEEN 0 AND 100),
    is_active BOOLEAN DEFAULT TRUE,
    expires_at TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS discounts (
    id SERIAL PRIMARY KEY,
    discount_type VARCHAR(50) NOT NULL CHECK (discount_type IN (
        'CUSTOMER_RANKING',     -- For high customer interest in a product
        'PURCHASE_FREQUENCY',   -- For frequently re-purchased items by a customer
        'BASKET_AFFINITY',      -- For product bundles
        'CLEARANCE',            -- For low stock items
        'FAST_VELOCITY'         -- For fast-selling items
    )),
    discount_percentage NUMERIC(5,2) NOT NULL CHECK (discount_percentage BETWEEN 0 AND 100),
    
    -- For single product discounts (CUSTOMER_RANKING, PURCHASE_FREQUENCY, CLEARANCE, FAST_VELOCITY, FRESH_STOCK)
    product_id INTEGER REFERENCES products(id) ON DELETE CASCADE,
    customer_id INTEGER REFERENCES customers(id) ON DELETE CASCADE, -- For customer-specific discounts
    
    -- For bundle discounts (BASKET_AFFINITY)
    bundle_id INTEGER REFERENCES product_bundles(id) ON DELETE CASCADE,
    product_ids JSONB, -- Array of product IDs for bundle discounts
    
    -- Validity
    is_active BOOLEAN DEFAULT TRUE,
    starts_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    expires_at TIMESTAMP WITH TIME ZONE,

    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,

    -- Ensure proper constraints
    CONSTRAINT discount_product_or_bundle CHECK (
        (product_id IS NOT NULL AND bundle_id IS NULL AND product_ids IS NULL) OR
        (product_id IS NULL AND bundle_id IS NOT NULL AND product_ids IS NOT NULL) OR
        (product_id IS NULL AND bundle_id IS NULL AND product_ids IS NOT NULL)
    )
);

CREATE TABLE IF NOT EXISTS cart_items (
    id SERIAL PRIMARY KEY,
    customer_id INTEGER NOT NULL REFERENCES customers(id) ON DELETE CASCADE,
    product_id INTEGER NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    quantity INTEGER NOT NULL DEFAULT 1 CHECK (quantity > 0),
    is_processed BOOLEAN NOT NULL DEFAULT FALSE,
    added_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS orders (
    id SERIAL PRIMARY KEY,
    customer_id INTEGER NOT NULL REFERENCES customers(id) ON DELETE CASCADE,
    status VARCHAR(50) NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'completed', 'failed', 'cancelled')),
    subtotal_before_discount NUMERIC(10,2) DEFAULT 0 CHECK (subtotal_before_discount >= 0),
    total_discount_amount NUMERIC(10,2) DEFAULT 0 CHECK (total_discount_amount >= 0),
    total_amount NUMERIC(10, 2) NOT NULL CHECK (total_amount >= 0),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Single product order items (no bundle discount applied)
CREATE TABLE IF NOT EXISTS order_items (
    id SERIAL PRIMARY KEY,
    order_id INTEGER NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    product_id INTEGER NOT NULL REFERENCES products(id) ON DELETE RESTRICT,
    quantity INTEGER NOT NULL CHECK (quantity > 0),
    unit_price NUMERIC(10, 2) NOT NULL CHECK (unit_price >= 0),
    original_unit_price NUMERIC(10, 2) NOT NULL CHECK (original_unit_price >= 0),
    discount_id INTEGER REFERENCES discounts(id) ON DELETE SET NULL,
    discount_amount NUMERIC(10, 2) DEFAULT 0 CHECK (discount_amount >= 0),
    line_total NUMERIC(10, 2) NOT NULL CHECK (line_total >= 0),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Bundle order items (products purchased together with bundle discount)
CREATE TABLE IF NOT EXISTS order_bundles (
    id SERIAL PRIMARY KEY,
    order_id INTEGER NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    bundle_id INTEGER NOT NULL REFERENCES product_bundles(id) ON DELETE RESTRICT,
    discount_id INTEGER NOT NULL REFERENCES discounts(id) ON DELETE RESTRICT,
    bundle_original_total NUMERIC(10, 2) NOT NULL CHECK (bundle_original_total >= 0),
    bundle_discount_amount NUMERIC(10, 2) NOT NULL CHECK (bundle_discount_amount >= 0),
    bundle_final_total NUMERIC(10, 2) NOT NULL CHECK (bundle_final_total >= 0),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Individual products within a bundle order
CREATE TABLE IF NOT EXISTS order_bundle_products (
    id SERIAL PRIMARY KEY,
    order_bundle_id INTEGER NOT NULL REFERENCES order_bundles(id) ON DELETE CASCADE,
    product_id INTEGER NOT NULL REFERENCES products(id) ON DELETE RESTRICT,
    quantity INTEGER NOT NULL CHECK (quantity > 0),
    unit_price NUMERIC(10, 2) NOT NULL CHECK (unit_price >= 0),
    line_total NUMERIC(10, 2) NOT NULL CHECK (line_total >= 0),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Track discount usage for analytics and limits
CREATE TABLE IF NOT EXISTS discount_usages (
    id SERIAL PRIMARY KEY,
    discount_id INTEGER NOT NULL REFERENCES discounts(id) ON DELETE CASCADE,
    customer_id INTEGER NOT NULL REFERENCES customers(id) ON DELETE CASCADE,
    order_id INTEGER NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    usage_type VARCHAR(20) NOT NULL CHECK (usage_type IN ('single', 'bundle')),
    order_item_id INTEGER, -- Reference to either single_order_items or bundle_order_items
    discount_amount NUMERIC(10, 2) NOT NULL CHECK (discount_amount >= 0),
    order_bundle_id INTEGER REFERENCES order_bundles(id),
    products_count INTEGER DEFAULT 1,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS payments (
    id SERIAL PRIMARY KEY,
    order_id INTEGER NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    payment_method VARCHAR(50) NOT NULL CHECK (payment_method IN ('credit_card', 'paypal', 'mpesa', 'bank_transfer')),
    amount NUMERIC(10, 2) NOT NULL CHECK (amount >= 0),
    status VARCHAR(50) NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'completed', 'failed', 'refunded')),
    transaction_id VARCHAR(255),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Sales tracking (unified view of all sales)
CREATE TABLE IF NOT EXISTS sales (
    id SERIAL PRIMARY KEY,
    order_id INTEGER NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    product_id INTEGER NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    sale_type VARCHAR(20) NOT NULL CHECK (sale_type IN ('single', 'bundle')),
    quantity INTEGER NOT NULL CHECK (quantity > 0),
    unit_price NUMERIC(10, 2) NOT NULL CHECK (unit_price >= 0),
    discount_applied BOOLEAN DEFAULT FALSE,
    discount_amount NUMERIC(10, 2) DEFAULT 0 CHECK (discount_amount >= 0),
    final_unit_price NUMERIC(10, 2) NOT NULL CHECK (final_unit_price >= 0),
    line_total NUMERIC(10, 2) NOT NULL CHECK (line_total >= 0),
    discount_data JSONB DEFAULT '{}',
    bundle_id INTEGER,
    bundle_discount_percentage NUMERIC(5,2),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);


-- ARIMA is used to predict when a product's stock is about to run low, when sales are getting high and thus trigger clearance sale or fast velocity
CREATE TABLE IF NOT EXISTS arima_predictions (
    id SERIAL PRIMARY KEY,
    product_id INTEGER NOT NULL,
    predicted_sales_velocity_value DECIMAL(10,2) NOT NULL, 
    predicted_low_stock_value DECIMAL(10,2) NOT NULL,
    confidence_interval JSONB, -- {"lower": 0.23, "upper": 0.87}
    prediction_date DATE NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (product_id) REFERENCES products(id) ON DELETE CASCADE,
    UNIQUE(product_id, predicted_sales_velocity_value, prediction_date)
);

CREATE TABLE IF NOT EXISTS discount_analytics (
    id SERIAL PRIMARY KEY,
    discount_type VARCHAR(50) NOT NULL, -- 'individual', 'bundle', 'event'
    total_offered INTEGER DEFAULT 0,
    total_used INTEGER DEFAULT 0,
    conversion_rate DECIMAL(5,4) DEFAULT 0,
    revenue_generated DECIMAL(10,2) DEFAULT 0,
    date DATE NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(discount_type, date)
);

-- Performance indexes
CREATE INDEX idx_products_category_id ON products(category_id);
CREATE INDEX idx_products_brand_id ON products(brand_id);
CREATE INDEX idx_products_is_available ON products(is_available);

CREATE INDEX idx_orders_customer_id ON orders(customer_id);
CREATE INDEX idx_orders_status ON orders(status);
CREATE INDEX idx_orders_created_at ON orders(created_at);

CREATE INDEX idx_order_items_order_id ON order_items(order_id);
CREATE INDEX idx_order_items_product_id ON order_items(product_id);
CREATE INDEX idx_order_items_discount_id ON order_items(discount_id);

CREATE INDEX idx_order_bundles_order_id ON order_bundles(order_id);
CREATE INDEX idx_order_bundles_bundle_id ON order_bundles(bundle_id);
CREATE INDEX idx_order_bundles_discount_id ON order_bundles(discount_id);

CREATE INDEX idx_discounts_type_active ON discounts(discount_type, is_active);
CREATE INDEX idx_discounts_product_id ON discounts(product_id);
CREATE INDEX idx_discounts_customer_id ON discounts(customer_id);
CREATE INDEX idx_discounts_bundle_id ON discounts(bundle_id);
CREATE INDEX idx_discounts_expires_at ON discounts(expires_at);

CREATE INDEX idx_discount_usages_discount_id ON discount_usages(discount_id);
CREATE INDEX idx_discount_usages_customer_id ON discount_usages(customer_id);

CREATE INDEX idx_customer_page_views_customer_id ON customer_page_views(customer_id);
CREATE INDEX idx_customer_page_views_product_id ON customer_page_views(product_id);
CREATE INDEX idx_customer_search_queries_customer_id ON customer_search_queries(customer_id);

CREATE INDEX idx_sales_product_id ON sales(product_id);
CREATE INDEX idx_sales_created_at ON sales(created_at);
CREATE INDEX idx_sales_sale_type ON sales(sale_type);

CREATE INDEX idx_stocks_product_id ON stocks(product_id);
CREATE INDEX idx_stock_changes_product_id ON stock_changes(product_id);

CREATE INDEX idx_basket_affinity_product_ids ON basket_affinity USING GIN (product_ids);
CREATE INDEX idx_product_bundles_active ON product_bundles(is_active);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS idx_product_bundles_active;
DROP INDEX IF EXISTS idx_basket_affinity_product_ids;
DROP INDEX IF EXISTS idx_stock_changes_product_id;
DROP INDEX IF EXISTS idx_stocks_product_id;
DROP INDEX IF EXISTS idx_sales_sale_type;
DROP INDEX IF EXISTS idx_sales_created_at;
DROP INDEX IF EXISTS idx_sales_product_id;
DROP INDEX IF EXISTS idx_customer_search_queries_customer_id;
DROP INDEX IF EXISTS idx_customer_page_views_product_id;
DROP INDEX IF EXISTS idx_customer_page_views_customer_id;
DROP INDEX IF EXISTS idx_discount_usages_customer_id;
DROP INDEX IF EXISTS idx_discount_usages_discount_id;
DROP INDEX IF EXISTS idx_discounts_expires_at;
DROP INDEX IF EXISTS idx_discounts_bundle_id;
DROP INDEX IF EXISTS idx_discounts_customer_id;
DROP INDEX IF EXISTS idx_discounts_product_id;
DROP INDEX IF EXISTS idx_discounts_type_active;
DROP INDEX IF EXISTS idx_order_bundles_discount_id;
DROP INDEX IF EXISTS idx_order_bundles_bundle_id;
DROP INDEX IF EXISTS idx_order_bundles_order_id;
DROP INDEX IF EXISTS idx_order_items_discount_id;
DROP INDEX IF EXISTS idx_order_items_product_id;
DROP INDEX IF EXISTS idx_order_items_order_id;
DROP INDEX IF EXISTS idx_orders_created_at;
DROP INDEX IF EXISTS idx_orders_status;
DROP INDEX IF EXISTS idx_orders_customer_id;
DROP INDEX IF EXISTS idx_products_is_available;
DROP INDEX IF EXISTS idx_products_brand_id;
DROP INDEX IF EXISTS idx_products_category_id;

DROP TABLE IF EXISTS discount_analytics;
DROP TABLE IF EXISTS arima_predictions;
DROP TABLE IF EXISTS sales;
DROP TABLE IF EXISTS payments;
DROP TABLE IF EXISTS discount_usages;
DROP TABLE IF EXISTS order_bundle_products;
DROP TABLE IF EXISTS order_bundles;
DROP TABLE IF EXISTS order_items;
DROP TABLE IF EXISTS orders;
DROP TABLE IF EXISTS cart_items;
DROP TABLE IF EXISTS discounts;
DROP TABLE IF EXISTS product_bundles;
DROP TABLE IF EXISTS basket_affinity;
DROP TABLE IF EXISTS customer_rankings;
DROP TABLE IF EXISTS customer_purchase_frequency;
DROP TABLE IF EXISTS customer_search_clicks;
DROP TABLE IF EXISTS customer_search_queries;
DROP TABLE IF EXISTS customer_page_views;
DROP TABLE IF EXISTS wishlist_items;
DROP TABLE IF EXISTS reviews;
DROP TABLE IF EXISTS customer_profiles;
DROP TABLE IF EXISTS customers;
DROP TABLE IF EXISTS admins;
DROP TABLE IF EXISTS serp_results;
DROP TABLE IF EXISTS price_recommendations;
DROP TABLE IF EXISTS stock_changes;
DROP TABLE IF EXISTS stocks;
DROP TABLE IF EXISTS product_metrics;
DROP TABLE IF EXISTS product_pricing;
DROP TABLE IF EXISTS product_images;
DROP TABLE IF EXISTS products;
DROP TABLE IF EXISTS categories;
DROP TABLE IF EXISTS brands;
-- +goose StatementEnd
