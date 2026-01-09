-- +goose Up
-- +goose StatementBegin

INSERT INTO brands (name) VALUES 
('Apple'), ('Samsung'), ('Nike'), ('Adidas'), ('Sony'), ('Microsoft'), 
('Canon'), ('Nikon'), ('HP'), ('Dell'), ('Lenovo'), ('ASUS'), 
('LG'), ('Panasonic'), ('Bose'), ('JBL'), ('Logitech'), ('Razer'),
('Under Armour'), ('Puma'), ('New Balance'), ('Converse'), 
('KitchenAid'), ('Cuisinart'), ('Dyson'), ('Shark');

INSERT INTO categories (name) VALUES 
('Smartphones'), ('Laptops'), ('Tablets'), ('Headphones'), ('Cameras'), 
('Gaming'), ('Sports Shoes'), ('Clothing'), ('Kitchen Appliances'), 
('Home Appliances'), ('Fitness Equipment'), ('Accessories');

-- Smartphones
INSERT INTO products (category_id, brand_id, name, description, is_available, attributes) VALUES
((SELECT id FROM categories WHERE name = 'Smartphones'), (SELECT id FROM brands WHERE name='Apple'), 'iPhone 15 Pro', 'Latest flagship smartphone with titanium build', true, '{"color":"Natural Titanium","storage":"256GB"}'),
((SELECT id FROM categories WHERE name = 'Smartphones'), (SELECT id FROM brands WHERE name='Apple'), 'iPhone 15', 'Premium smartphone with advanced camera system', true, '{"color":"Blue","storage":"128GB"}'),
((SELECT id FROM categories WHERE name = 'Smartphones'), (SELECT id FROM brands WHERE name='Samsung'), 'Galaxy S24 Ultra', 'Android flagship with S Pen and AI features', true, '{"color":"Black","storage":"512GB"}'),
((SELECT id FROM categories WHERE name = 'Smartphones'), (SELECT id FROM brands WHERE name='Samsung'), 'Galaxy S24', 'High-performance Android smartphone', true, '{"color":"Violet","storage":"256GB"}'),
((SELECT id FROM categories WHERE name = 'Smartphones'), (SELECT id FROM brands WHERE name='Samsung'), 'Galaxy A54', 'Mid-range smartphone with great camera', true, '{"color":"White","storage":"128GB"}'),
((SELECT id FROM categories WHERE name = 'Smartphones'), (SELECT id FROM brands WHERE name='Apple'), 'iPhone 14 Pro Max', 'Previous generation flagship', true, '{"color":"Gold","storage":"256GB"}'),
((SELECT id FROM categories WHERE name = 'Smartphones'), (SELECT id FROM brands WHERE name='Samsung'), 'Galaxy Z Fold5', 'Foldable smartphone', true, '{"color":"Gray","storage":"512GB"}'),
((SELECT id FROM categories WHERE name = 'Smartphones'), (SELECT id FROM brands WHERE name='Samsung'), 'Galaxy Z Flip5', 'Compact foldable phone', true, '{"color":"Pink","storage":"256GB"}'),
((SELECT id FROM categories WHERE name = 'Smartphones'), (SELECT id FROM brands WHERE name='Apple'), 'iPhone SE (2022)', 'Affordable compact iPhone', true, '{"color":"Red","storage":"64GB"}'),
((SELECT id FROM categories WHERE name = 'Smartphones'), (SELECT id FROM brands WHERE name='Samsung'), 'Galaxy S23 FE', 'Fan Edition Android smartphone', true, '{"color":"Mint","storage":"128GB"}');

-- Laptops
INSERT INTO products (category_id, brand_id, name, description, is_available, attributes) VALUES
((SELECT id FROM categories WHERE name = 'Laptops'), (SELECT id FROM brands WHERE name='HP'), 'HP Spectre x360', 'Premium convertible laptop', true, '{"ram":"16GB","storage":"1TB SSD"}'),
((SELECT id FROM categories WHERE name = 'Laptops'), (SELECT id FROM brands WHERE name='Dell'), 'Dell XPS 13', 'Ultra-portable premium laptop', true, '{"ram":"16GB","storage":"512GB SSD"}'),
((SELECT id FROM categories WHERE name = 'Laptops'), (SELECT id FROM brands WHERE name='Lenovo'), 'ThinkPad X1 Carbon', 'Business ultrabook', true, '{"ram":"32GB","storage":"1TB SSD"}'),
((SELECT id FROM categories WHERE name = 'Laptops'), (SELECT id FROM brands WHERE name='ASUS'), 'ROG Zephyrus G14', 'Gaming laptop with AMD Ryzen', true, '{"ram":"16GB","gpu":"RTX 4060"}'),
((SELECT id FROM categories WHERE name = 'Laptops'), (SELECT id FROM brands WHERE name='Apple'), 'MacBook Pro 16"', 'Professional laptop for creators', true, '{"ram":"32GB","chip":"M2 Max"}'),
((SELECT id FROM categories WHERE name = 'Laptops'), (SELECT id FROM brands WHERE name='Apple'), 'MacBook Air M2', 'Lightweight laptop with M2 chip', true, '{"ram":"8GB","chip":"M2"}'),
((SELECT id FROM categories WHERE name = 'Laptops'), (SELECT id FROM brands WHERE name='Microsoft'), 'Surface Laptop 5', 'Premium Windows laptop', true, '{"ram":"16GB","storage":"512GB SSD"}'),
((SELECT id FROM categories WHERE name = 'Laptops'), (SELECT id FROM brands WHERE name='ASUS'), 'Zenbook Pro 14', 'Creative professional laptop', true, '{"ram":"16GB","storage":"1TB SSD"}'),
((SELECT id FROM categories WHERE name = 'Laptops'), (SELECT id FROM brands WHERE name='Dell'), 'Dell Inspiron 15', 'Affordable everyday laptop', true, '{"ram":"8GB","storage":"256GB SSD"}'),
((SELECT id FROM categories WHERE name = 'Laptops'), (SELECT id FROM brands WHERE name='HP'), 'HP Pavilion 14', 'Student-friendly laptop', true, '{"ram":"8GB","storage":"512GB SSD"}');

-- Tablets
INSERT INTO products (category_id, brand_id, name, description, is_available, attributes) VALUES
((SELECT id FROM categories WHERE name = 'Tablets'), (SELECT id FROM brands WHERE name='Apple'), 'iPad Pro 12.9"', 'Professional tablet with M2 chip', true, '{"storage":"256GB","color":"Silver"}'),
((SELECT id FROM categories WHERE name = 'Tablets'), (SELECT id FROM brands WHERE name='Apple'), 'iPad Air', 'Versatile tablet for work and play', true, '{"storage":"64GB","color":"Blue"}'),
((SELECT id FROM categories WHERE name = 'Tablets'), (SELECT id FROM brands WHERE name='Samsung'), 'Galaxy Tab S9', 'Android tablet with S Pen', true, '{"storage":"128GB","color":"Graphite"}'),
((SELECT id FROM categories WHERE name = 'Tablets'), (SELECT id FROM brands WHERE name='Microsoft'), 'Surface Pro 9', 'Windows tablet with keyboard', true, '{"storage":"256GB","color":"Platinum"}'),
((SELECT id FROM categories WHERE name = 'Tablets'), (SELECT id FROM brands WHERE name='Samsung'), 'Galaxy Tab A8', 'Affordable Android tablet', true, '{"storage":"64GB","color":"Silver"}'),
((SELECT id FROM categories WHERE name = 'Tablets'), (SELECT id FROM brands WHERE name='Apple'), 'iPad Mini', 'Compact tablet for portability', true, '{"storage":"64GB","color":"Purple"}');

-- Headphones
INSERT INTO products (category_id, brand_id, name, description, is_available, attributes) VALUES
((SELECT id FROM categories WHERE name = 'Headphones'), (SELECT id FROM brands WHERE name='Bose'), 'QuietComfort 45', 'Wireless noise-canceling headphones', true, '{"type":"Over-ear","color":"Black"}'),
((SELECT id FROM categories WHERE name = 'Headphones'), (SELECT id FROM brands WHERE name='JBL'), 'Live 660NC', 'Wireless over-ear headphones', true, '{"type":"Over-ear","color":"Blue"}'),
((SELECT id FROM categories WHERE name = 'Headphones'), (SELECT id FROM brands WHERE name='Sony'), 'WH-1000XM5', 'Premium noise-canceling headphones', true, '{"type":"Over-ear","color":"Silver"}'),
((SELECT id FROM categories WHERE name = 'Headphones'), (SELECT id FROM brands WHERE name='Apple'), 'AirPods Pro 2', 'Wireless earbuds with ANC', true, '{"type":"Earbuds","color":"White"}'),
((SELECT id FROM categories WHERE name = 'Headphones'), (SELECT id FROM brands WHERE name='Samsung'), 'Galaxy Buds2 Pro', 'Premium wireless earbuds', true, '{"type":"Earbuds","color":"Graphite"}'),
((SELECT id FROM categories WHERE name = 'Headphones'), (SELECT id FROM brands WHERE name='Sony'), 'WF-1000XM4', 'Premium wireless earbuds', true, '{"type":"Earbuds","color":"Black"}'),
((SELECT id FROM categories WHERE name = 'Headphones'), (SELECT id FROM brands WHERE name='Bose'), 'SoundLink Revolve+', 'Portable Bluetooth speaker', true, '{"type":"Speaker","color":"Silver"}'),
((SELECT id FROM categories WHERE name = 'Headphones'), (SELECT id FROM brands WHERE name='JBL'), 'Clip 4', 'Ultra-portable Bluetooth speaker', true, '{"type":"Speaker","color":"Red"}');

-- Cameras
INSERT INTO products (category_id, brand_id, name, description, is_available, attributes) VALUES
((SELECT id FROM categories WHERE name = 'Cameras'), (SELECT id FROM brands WHERE name='Canon'), 'EOS R6 Mark II', 'Full-frame mirrorless camera', true, '{"megapixels":"24.2MP","mount":"RF"}'),
((SELECT id FROM categories WHERE name = 'Cameras'), (SELECT id FROM brands WHERE name='Nikon'), 'Z6 II', 'Full-frame mirrorless camera', true, '{"megapixels":"24.5MP","mount":"Z"}'),
((SELECT id FROM categories WHERE name = 'Cameras'), (SELECT id FROM brands WHERE name='Sony'), 'A7 IV', 'Professional mirrorless camera', true, '{"megapixels":"33MP","mount":"E"}'),
((SELECT id FROM categories WHERE name = 'Cameras'), (SELECT id FROM brands WHERE name='Canon'), 'PowerShot G7X', 'Compact digital camera', true, '{"megapixels":"20.1MP","mount":"Fixed"}'),
((SELECT id FROM categories WHERE name = 'Cameras'), (SELECT id FROM brands WHERE name='Canon'), 'EOS R50', 'Entry-level mirrorless camera', true, '{"megapixels":"24.2MP","mount":"RF"}'),
((SELECT id FROM categories WHERE name = 'Cameras'), (SELECT id FROM brands WHERE name='Nikon'), 'D3500', 'DSLR camera for beginners', true, '{"megapixels":"24.2MP","mount":"F"}'),
((SELECT id FROM categories WHERE name = 'Cameras'), (SELECT id FROM brands WHERE name='Sony'), 'Cyber-shot RX100 VII', 'Premium compact camera', true, '{"megapixels":"20.1MP","mount":"Fixed"}'),
((SELECT id FROM categories WHERE name = 'Cameras'), (SELECT id FROM brands WHERE name='Panasonic'), 'Lumix GH6', 'Micro Four Thirds mirrorless camera', true, '{"megapixels":"25.2MP","mount":"MFT"}');

-- Gaming
INSERT INTO products (category_id, brand_id, name, description, is_available, attributes) VALUES
((SELECT id FROM categories WHERE name = 'Gaming'), (SELECT id FROM brands WHERE name='Microsoft'), 'Xbox Series X', 'Next-gen gaming console', true, '{"storage":"1TB","color":"Black"}'),
((SELECT id FROM categories WHERE name = 'Gaming'), (SELECT id FROM brands WHERE name='Sony'), 'PlayStation 5', 'Latest gaming console', true, '{"storage":"825GB","color":"White"}'),
((SELECT id FROM categories WHERE name = 'Gaming'), (SELECT id FROM brands WHERE name='Razer'), 'DeathAdder V3', 'Gaming mouse', true, '{"dpi":"30000","color":"Black"}'),
((SELECT id FROM categories WHERE name = 'Gaming'), (SELECT id FROM brands WHERE name='Logitech'), 'MX Master 3S', 'Productivity mouse', true, '{"dpi":"8000","color":"Gray"}'),
((SELECT id FROM categories WHERE name = 'Gaming'), (SELECT id FROM brands WHERE name='Logitech'), 'G Pro X Superlight', 'Ultra-light gaming mouse', true, '{"dpi":"25600","color":"White"}'),
((SELECT id FROM categories WHERE name = 'Gaming'), (SELECT id FROM brands WHERE name='Razer'), 'Huntsman V2', 'Mechanical gaming keyboard', true, '{"switch":"Optical","color":"Black"}'),
((SELECT id FROM categories WHERE name = 'Gaming'), (SELECT id FROM brands WHERE name='Sony'), 'DualSense Wireless Controller', 'PS5 controller', true, '{"color":"Midnight Black"}'),
((SELECT id FROM categories WHERE name = 'Gaming'), (SELECT id FROM brands WHERE name='Microsoft'), 'Xbox Elite Series 2 Controller', 'Premium Xbox controller', true, '{"color":"Black"}');

-- Sport Shoes
INSERT INTO products (category_id, brand_id, name, description, is_available, attributes) VALUES
((SELECT id FROM categories WHERE name = 'Sports Shoes'), (SELECT id FROM brands WHERE name='Nike'), 'Air Max 270', 'Comfortable lifestyle sneakers', true, '{"size":"10","color":"White"}'),
((SELECT id FROM categories WHERE name = 'Sports Shoes'), (SELECT id FROM brands WHERE name='Adidas'), 'Ultraboost 22', 'Running shoes with Boost technology', true, '{"size":"9","color":"Black"}'),
((SELECT id FROM categories WHERE name = 'Sports Shoes'), (SELECT id FROM brands WHERE name='Under Armour'), 'Curry 10', 'Basketball shoes', true, '{"size":"11","color":"Blue"}'),
((SELECT id FROM categories WHERE name = 'Sports Shoes'), (SELECT id FROM brands WHERE name='Puma'), 'RS-X', 'Retro-inspired sneakers', true, '{"size":"8","color":"Red"}'),
((SELECT id FROM categories WHERE name = 'Sports Shoes'), (SELECT id FROM brands WHERE name='New Balance'), 'Fresh Foam X', 'Comfortable running shoes', true, '{"size":"10","color":"Gray"}'),
((SELECT id FROM categories WHERE name = 'Sports Shoes'), (SELECT id FROM brands WHERE name='Converse'), 'Chuck Taylor All Star', 'Classic canvas sneakers', true, '{"size":"9","color":"Black"}'),
((SELECT id FROM categories WHERE name = 'Sports Shoes'), (SELECT id FROM brands WHERE name='Nike'), 'React Infinity Run', 'Premium running shoes', true, '{"size":"10","color":"Green"}'),
((SELECT id FROM categories WHERE name = 'Sports Shoes'), (SELECT id FROM brands WHERE name='Adidas'), 'NMD_R1', 'Street-style sneakers', true, '{"size":"8","color":"White"}'),
((SELECT id FROM categories WHERE name = 'Sports Shoes'), (SELECT id FROM brands WHERE name='Puma'), 'Future Rider', 'Retro running shoes', true, '{"size":"9","color":"Yellow"}'),
((SELECT id FROM categories WHERE name = 'Sports Shoes'), (SELECT id FROM brands WHERE name='New Balance'), '574 Core', 'Classic running shoes', true, '{"size":"10","color":"Navy"}');

-- Clothing
INSERT INTO products (category_id, brand_id, name, description, is_available, attributes) VALUES
((SELECT id FROM categories WHERE name = 'Clothing'), (SELECT id FROM brands WHERE name='Nike'), 'Dri-FIT T-Shirt', 'Moisture-wicking athletic shirt', true, '{"size":"M","color":"Black"}'),
((SELECT id FROM categories WHERE name = 'Clothing'), (SELECT id FROM brands WHERE name='Adidas'), 'Essentials Hoodie', 'Comfortable cotton hoodie', true, '{"size":"L","color":"Gray"}'),
((SELECT id FROM categories WHERE name = 'Clothing'), (SELECT id FROM brands WHERE name='Under Armour'), 'HeatGear Tank', 'Athletic tank top', true, '{"size":"S","color":"Blue"}'),
((SELECT id FROM categories WHERE name = 'Clothing'), (SELECT id FROM brands WHERE name='Puma'), 'Training Shorts', 'Lightweight workout shorts', true, '{"size":"M","color":"Black"}'),
((SELECT id FROM categories WHERE name = 'Clothing'), (SELECT id FROM brands WHERE name='Nike'), 'Tech Fleece Joggers', 'Premium athletic pants', true, '{"size":"L","color":"Gray"}'),
((SELECT id FROM categories WHERE name = 'Clothing'), (SELECT id FROM brands WHERE name='Adidas'), 'Originals Track Jacket', 'Retro-style jacket', true, '{"size":"M","color":"Red"}'),
((SELECT id FROM categories WHERE name = 'Clothing'), (SELECT id FROM brands WHERE name='Puma'), 'Evostripe Tee', 'Performance t-shirt', true, '{"size":"L","color":"White"}'),
((SELECT id FROM categories WHERE name = 'Clothing'), (SELECT id FROM brands WHERE name='Under Armour'), 'Rival Fleece Hoodie', 'Warm athletic hoodie', true, '{"size":"XL","color":"Green"}');

-- Kitchen
INSERT INTO products (category_id, brand_id, name, description, is_available, attributes) VALUES
((SELECT id FROM categories WHERE name = 'Kitchen Appliances'), (SELECT id FROM brands WHERE name='KitchenAid'), 'Stand Mixer Professional', 'Heavy-duty stand mixer', true, '{"color":"Red","capacity":"6qt"}'),
((SELECT id FROM categories WHERE name = 'Kitchen Appliances'), (SELECT id FROM brands WHERE name='Cuisinart'), 'Food Processor Elite', '14-cup food processor', true, '{"color":"Silver","capacity":"14cup"}'),
((SELECT id FROM categories WHERE name = 'Kitchen Appliances'), (SELECT id FROM brands WHERE name='KitchenAid'), 'Coffee Maker Thermal', 'Programmable coffee maker', true, '{"color":"Black","capacity":"12cup"}'),
((SELECT id FROM categories WHERE name = 'Kitchen Appliances'), (SELECT id FROM brands WHERE name='Cuisinart'), 'Blender Power', 'High-performance blender', true, '{"color":"White","capacity":"2L"}'),
((SELECT id FROM categories WHERE name = 'Kitchen Appliances'), (SELECT id FROM brands WHERE name='KitchenAid'), 'Immersion Blender', 'Hand blender with attachments', true, '{"color":"Silver","speed":"5"}'),
((SELECT id FROM categories WHERE name = 'Kitchen Appliances'), (SELECT id FROM brands WHERE name='Cuisinart'), 'Rice Cooker Fuzzy Logic', 'Advanced rice cooker', true, '{"color":"Gray","capacity":"5L"}'),
((SELECT id FROM categories WHERE name = 'Kitchen Appliances'), (SELECT id FROM brands WHERE name='KitchenAid'), 'Toaster 4-Slice', 'Wide slot toaster', true, '{"color":"Red","slots":"4"}'),
((SELECT id FROM categories WHERE name = 'Kitchen Appliances'), (SELECT id FROM brands WHERE name='Cuisinart'), 'Electric Kettle', 'Fast boiling kettle', true, '{"color":"Black","capacity":"1.7L"}');

-- Home Appliances
INSERT INTO products (category_id, brand_id, name, description, is_available, attributes) VALUES
((SELECT id FROM categories WHERE name = 'Home Appliances'), (SELECT id FROM brands WHERE name='Dyson'), 'V15 Detect', 'Cordless vacuum cleaner', true, '{"color":"Yellow","type":"Cordless"}'),
((SELECT id FROM categories WHERE name = 'Home Appliances'), (SELECT id FROM brands WHERE name='Shark'), 'Navigator Professional', 'Upright vacuum cleaner', true, '{"color":"Blue","type":"Upright"}'),
((SELECT id FROM categories WHERE name = 'Home Appliances'), (SELECT id FROM brands WHERE name='LG'), 'OLED C3 55"', '4K OLED Smart TV', true, '{"size":"55inch","resolution":"4K"}'),
((SELECT id FROM categories WHERE name = 'Home Appliances'), (SELECT id FROM brands WHERE name='Panasonic'), 'VIERA 65"', '4K LED Smart TV', true, '{"size":"65inch","resolution":"4K"}'),
((SELECT id FROM categories WHERE name = 'Home Appliances'), (SELECT id FROM brands WHERE name='Dyson'), 'Air Purifier', 'HEPA air purification system', true, '{"color":"White","type":"HEPA"}'),
((SELECT id FROM categories WHERE name = 'Home Appliances'), (SELECT id FROM brands WHERE name='Shark'), 'Robot Vacuum', 'Self-navigating vacuum cleaner', true, '{"color":"Gray","type":"Robot"}'),
((SELECT id FROM categories WHERE name = 'Home Appliances'), (SELECT id FROM brands WHERE name='LG'), 'Dual Inverter AC', 'Energy-efficient air conditioner', true, '{"capacity":"18000BTU","color":"White"}'),
((SELECT id FROM categories WHERE name = 'Home Appliances'), (SELECT id FROM brands WHERE name='Panasonic'), 'Microwave Oven', 'Compact microwave oven', true, '{"capacity":"23L","color":"Silver"}');

-- Fitness
INSERT INTO products (category_id, brand_id, name, description, is_available, attributes) VALUES 
((SELECT id FROM categories WHERE name = 'Fitness Equipment'), (SELECT id FROM brands WHERE name='Nike'), 'Adjustable Dumbbells', 'Space-saving weight set', true, '{"weight":"50lb","color":"Black"}'),
((SELECT id FROM categories WHERE name = 'Fitness Equipment'), (SELECT id FROM brands WHERE name='Adidas'), 'Yoga Mat Premium', 'Non-slip exercise mat', true, '{"thickness":"6mm","color":"Purple"}'),
((SELECT id FROM categories WHERE name = 'Fitness Equipment'), (SELECT id FROM brands WHERE name='Under Armour'), 'Resistance Bands Set', 'Multi-resistance training bands', true, '{"bands":"5","color":"Multi"}'),
((SELECT id FROM categories WHERE name = 'Fitness Equipment'), (SELECT id FROM brands WHERE name='Nike'), 'Foam Roller', 'Muscle recovery tool', true, '{"length":"18inch","color":"Blue"}'),
((SELECT id FROM categories WHERE name = 'Fitness Equipment'), (SELECT id FROM brands WHERE name='Adidas'), 'Speed Rope', 'Professional jump rope', true, '{"length":"9ft","color":"Black"}'),
((SELECT id FROM categories WHERE name = 'Fitness Equipment'), (SELECT id FROM brands WHERE name='Under Armour'), 'Weighted Vest', 'Adjustable weight vest', true, '{"weight":"20lb","color":"Gray"}'),
((SELECT id FROM categories WHERE name = 'Fitness Equipment'), (SELECT id FROM brands WHERE name='Nike'), 'Kettlebell Set', 'Cast iron kettlebells', true, '{"weight":"10kg","color":"Black"}'),
((SELECT id FROM categories WHERE name = 'Fitness Equipment'), (SELECT id FROM brands WHERE name='Adidas'), 'Push Up Bars', 'Ergonomic push up bars', true, '{"color":"Black"}');

-- Accessories
INSERT INTO products (category_id, brand_id, name, description, is_available, attributes) VALUES
((SELECT id FROM categories WHERE name = 'Accessories'), (SELECT id FROM brands WHERE name='Apple'), 'MagSafe Charger', 'Wireless charging pad', true, '{"color":"White","power":"15W"}'),
((SELECT id FROM categories WHERE name = 'Accessories'), (SELECT id FROM brands WHERE name='Samsung'), 'Wireless Charger Stand', 'Fast wireless charging stand', true, '{"color":"Black","power":"15W"}'),
((SELECT id FROM categories WHERE name = 'Accessories'), (SELECT id FROM brands WHERE name='Logitech'), 'Webcam C920s', 'HD webcam with privacy shutter', true, '{"resolution":"1080p","color":"Black"}'),
((SELECT id FROM categories WHERE name = 'Accessories'), (SELECT id FROM brands WHERE name='Razer'), 'Mechanical Keyboard', 'RGB gaming keyboard', true, '{"switch":"Green","color":"Black"}'),
((SELECT id FROM categories WHERE name = 'Accessories'), (SELECT id FROM brands WHERE name='Apple'), 'Lightning Cable', 'Fast charging cable', true, '{"length":"1m","color":"White"}'),
((SELECT id FROM categories WHERE name = 'Accessories'), (SELECT id FROM brands WHERE name='Samsung'), 'USB-C Hub', 'Multi-port connectivity hub', true, '{"ports":"6","color":"Gray"}'),
((SELECT id FROM categories WHERE name = 'Accessories'), (SELECT id FROM brands WHERE name='Logitech'), 'Wireless Mouse M185', 'Compact wireless mouse', true, '{"color":"Blue"}'),
((SELECT id FROM categories WHERE name = 'Accessories'), (SELECT id FROM brands WHERE name='Razer'), 'Mouse Pad Goliathus', 'Large gaming mouse pad', true, '{"size":"XXL","color":"Black"}');

INSERT INTO product_images (product_id)
SELECT id
FROM products;

INSERT INTO product_pricing (product_id, base_price)
SELECT 
    id,
    CASE 
        WHEN category_id = 1 THEN ROUND((RANDOM() * 800 + 200)::numeric, 0) + 0.99  -- Smartphones: $200-1000
        WHEN category_id = 2 THEN ROUND((RANDOM() * 1500 + 500)::numeric, 0) + 0.99 -- Laptops: $500-2000
        WHEN category_id = 3 THEN ROUND((RANDOM() * 600 + 200)::numeric, 0) + 0.99  -- Tablets: $200-800
        WHEN category_id = 4 THEN ROUND((RANDOM() * 300 + 50)::numeric, 0) + 0.99   -- Headphones: $50-350
        WHEN category_id = 5 THEN ROUND((RANDOM() * 1200 + 300)::numeric, 0) + 0.99 -- Cameras: $300-1500
        WHEN category_id = 6 THEN ROUND((RANDOM() * 500 + 50)::numeric, 0) + 0.99   -- Gaming: $50-550
        WHEN category_id = 7 THEN ROUND((RANDOM() * 150 + 50)::numeric, 0) + 0.99   -- Shoes: $50-200
        WHEN category_id = 8 THEN ROUND((RANDOM() * 80 + 20)::numeric, 0) + 0.99    -- Clothing: $20-100
        WHEN category_id = 9 THEN ROUND((RANDOM() * 400 + 100)::numeric, 0) + 0.99  -- Kitchen: $100-500
        WHEN category_id = 10 THEN ROUND((RANDOM() * 800 + 200)::numeric, 0) + 0.99 -- Home: $200-1000
        WHEN category_id = 11 THEN ROUND((RANDOM() * 200 + 30)::numeric, 0) + 0.99  -- Fitness: $30-230
        ELSE ROUND((RANDOM() * 100 + 10)::numeric, 0) + 0.99                        -- Accessories: $10-110
    END as base_price
FROM products;

INSERT INTO product_metrics (product_id, average_rating, review_count, total_sales_count, total_revenue, sales_velocity_7d, sales_velocity_30d)
SELECT id, 0, 0, 0, 0, 0, 0
FROM products;

INSERT INTO stocks (product_id, quantity, last_restocked_at)
SELECT 
    id,
    FLOOR(RANDOM() * 200 + 10)::integer as quantity,
    CURRENT_TIMESTAMP - (RANDOM() * INTERVAL '30 days') as last_restocked_at
FROM products;

-- golang bcrypt I'm using "password" -> $2a$10$ukhKBrdof1adF9ly8VQKUOn/Ccv4vIFPOeSVA4nTZhqU58.u8HeQe
INSERT INTO admins (username, email, password_hash, is_active, email_verified_at) VALUES
('daniel', 'danielnjaramba8@gmail.com', '$2a$10$ukhKBrdof1adF9ly8VQKUOn/Ccv4vIFPOeSVA4nTZhqU58.u8HeQe', true, CURRENT_TIMESTAMP);

-- Insert Customers (50 customers for good test data)
INSERT INTO customers (username, email, password_hash, is_active, email_verified_at) VALUES
('john_doe', 'john.doe@email.com', '$2a$10$ukhKBrdof1adF9ly8VQKUOn/Ccv4vIFPOeSVA4nTZhqU58.u8HeQe', true, CURRENT_TIMESTAMP),
('jane_smith', 'jane.smith@email.com', '$2a$10$ukhKBrdof1adF9ly8VQKUOn/Ccv4vIFPOeSVA4nTZhqU58.u8HeQe', true, CURRENT_TIMESTAMP),
('mike_johnson', 'mike.j@email.com', '$2a$10$ukhKBrdof1adF9ly8VQKUOn/Ccv4vIFPOeSVA4nTZhqU58.u8HeQe', true, CURRENT_TIMESTAMP),
('sarah_wilson', 'sarah.w@email.com', '$2a$10$ukhKBrdof1adF9ly8VQKUOn/Ccv4vIFPOeSVA4nTZhqU58.u8HeQe', true, CURRENT_TIMESTAMP),
('david_brown', 'david.b@email.com', '$2a$10$ukhKBrdof1adF9ly8VQKUOn/Ccv4vIFPOeSVA4nTZhqU58.u8HeQe', true, CURRENT_TIMESTAMP),
('lisa_taylor', 'lisa.t@email.com', '$2a$10$ukhKBrdof1adF9ly8VQKUOn/Ccv4vIFPOeSVA4nTZhqU58.u8HeQe', true, CURRENT_TIMESTAMP),
('robert_davis', 'robert.d@email.com', '$2a$10$ukhKBrdof1adF9ly8VQKUOn/Ccv4vIFPOeSVA4nTZhqU58.u8HeQe', true, CURRENT_TIMESTAMP),
('emily_miller', 'emily.m@email.com', '$2a$10$ukhKBrdof1adF9ly8VQKUOn/Ccv4vIFPOeSVA4nTZhqU58.u8HeQe', true, CURRENT_TIMESTAMP),
('james_wilson', 'james.w@email.com', '$2a$10$ukhKBrdof1adF9ly8VQKUOn/Ccv4vIFPOeSVA4nTZhqU58.u8HeQe', true, CURRENT_TIMESTAMP),
('maria_garcia', 'maria.g@email.com', '$2a$10$ukhKBrdof1adF9ly8VQKUOn/Ccv4vIFPOeSVA4nTZhqU58.u8HeQe', true, CURRENT_TIMESTAMP),
('chris_anderson', 'chris.a@email.com', '$2a$10$ukhKBrdof1adF9ly8VQKUOn/Ccv4vIFPOeSVA4nTZhqU58.u8HeQe', true, CURRENT_TIMESTAMP),
('amy_thomas', 'amy.t@email.com', '$2a$10$ukhKBrdof1adF9ly8VQKUOn/Ccv4vIFPOeSVA4nTZhqU58.u8HeQe', true, CURRENT_TIMESTAMP),
('kevin_martinez', 'kevin.m@email.com', '$2a$10$ukhKBrdof1adF9ly8VQKUOn/Ccv4vIFPOeSVA4nTZhqU58.u8HeQe', true, CURRENT_TIMESTAMP),
('rachel_lee', 'rachel.l@email.com', '$2a$10$ukhKBrdof1adF9ly8VQKUOn/Ccv4vIFPOeSVA4nTZhqU58.u8HeQe', true, CURRENT_TIMESTAMP),
('daniel_white', 'daniel.w@email.com', '$2a$10$ukhKBrdof1adF9ly8VQKUOn/Ccv4vIFPOeSVA4nTZhqU58.u8HeQe', true, CURRENT_TIMESTAMP),
('jessica_harris', 'jessica.h@email.com', '$2a$10$ukhKBrdof1adF9ly8VQKUOn/Ccv4vIFPOeSVA4nTZhqU58.u8HeQe', true, CURRENT_TIMESTAMP),
('matthew_clark', 'matthew.c@email.com', '$2a$10$ukhKBrdof1adF9ly8VQKUOn/Ccv4vIFPOeSVA4nTZhqU58.u8HeQe', true, CURRENT_TIMESTAMP),
('ashley_lewis', 'ashley.l@email.com', '$2a$10$ukhKBrdof1adF9ly8VQKUOn/Ccv4vIFPOeSVA4nTZhqU58.u8HeQe', true, CURRENT_TIMESTAMP),
('ryan_walker', 'ryan.w@email.com', '$2a$10$ukhKBrdof1adF9ly8VQKUOn/Ccv4vIFPOeSVA4nTZhqU58.u8HeQe', true, CURRENT_TIMESTAMP),
('nicole_young', 'nicole.y@email.com', '$2a$10$ukhKBrdof1adF9ly8VQKUOn/Ccv4vIFPOeSVA4nTZhqU58.u8HeQe', true, CURRENT_TIMESTAMP),
('brandon_king', 'brandon.k@email.com', '$2a$10$ukhKBrdof1adF9ly8VQKUOn/Ccv4vIFPOeSVA4nTZhqU58.u8HeQe', true, CURRENT_TIMESTAMP),
('stephanie_wright', 'stephanie.w@email.com', '$2a$10$ukhKBrdof1adF9ly8VQKUOn/Ccv4vIFPOeSVA4nTZhqU58.u8HeQe', true, CURRENT_TIMESTAMP),
('justin_lopez', 'justin.l@email.com', '$2a$10$ukhKBrdof1adF9ly8VQKUOn/Ccv4vIFPOeSVA4nTZhqU58.u8HeQe', true, CURRENT_TIMESTAMP),
('melissa_hill', 'melissa.h@email.com', '$2a$10$ukhKBrdof1adF9ly8VQKUOn/Ccv4vIFPOeSVA4nTZhqU58.u8HeQe', true, CURRENT_TIMESTAMP),
('tyler_green', 'tyler.g@email.com', '$2a$10$ukhKBrdof1adF9ly8VQKUOn/Ccv4vIFPOeSVA4nTZhqU58.u8HeQe', true, CURRENT_TIMESTAMP),
('amanda_adams', 'amanda.a@email.com', '$2a$10$ukhKBrdof1adF9ly8VQKUOn/Ccv4vIFPOeSVA4nTZhqU58.u8HeQe', true, CURRENT_TIMESTAMP),
('joshua_baker', 'joshua.b@email.com', '$2a$10$ukhKBrdof1adF9ly8VQKUOn/Ccv4vIFPOeSVA4nTZhqU58.u8HeQe', true, CURRENT_TIMESTAMP),
('megan_nelson', 'megan.n@email.com', '$2a$10$ukhKBrdof1adF9ly8VQKUOn/Ccv4vIFPOeSVA4nTZhqU58.u8HeQe', true, CURRENT_TIMESTAMP),
('andrew_carter', 'andrew.c@email.com', '$2a$10$ukhKBrdof1adF9ly8VQKUOn/Ccv4vIFPOeSVA4nTZhqU58.u8HeQe', true, CURRENT_TIMESTAMP),
('laura_mitchell', 'laura.m@email.com', '$2a$10$ukhKBrdof1adF9ly8VQKUOn/Ccv4vIFPOeSVA4nTZhqU58.u8HeQe', true, CURRENT_TIMESTAMP),
('nathan_perez', 'nathan.p@email.com', '$2a$10$ukhKBrdof1adF9ly8VQKUOn/Ccv4vIFPOeSVA4nTZhqU58.u8HeQe', true, CURRENT_TIMESTAMP),
('kimberly_roberts', 'kimberly.r@email.com', '$2a$10$ukhKBrdof1adF9ly8VQKUOn/Ccv4vIFPOeSVA4nTZhqU58.u8HeQe', true, CURRENT_TIMESTAMP),
('zachary_turner', 'zachary.t@email.com', '$2a$10$ukhKBrdof1adF9ly8VQKUOn/Ccv4vIFPOeSVA4nTZhqU58.u8HeQe', true, CURRENT_TIMESTAMP),
('samantha_phillips', 'samantha.p@email.com', '$2a$10$ukhKBrdof1adF9ly8VQKUOn/Ccv4vIFPOeSVA4nTZhqU58.u8HeQe', true, CURRENT_TIMESTAMP),
('gregory_campbell', 'gregory.c@email.com', '$2a$10$ukhKBrdof1adF9ly8VQKUOn/Ccv4vIFPOeSVA4nTZhqU58.u8HeQe', true, CURRENT_TIMESTAMP),
('michelle_parker', 'michelle.p@email.com', '$2a$10$ukhKBrdof1adF9ly8VQKUOn/Ccv4vIFPOeSVA4nTZhqU58.u8HeQe', true, CURRENT_TIMESTAMP),
('jacob_evans', 'jacob.e@email.com', '$2a$10$ukhKBrdof1adF9ly8VQKUOn/Ccv4vIFPOeSVA4nTZhqU58.u8HeQe', true, CURRENT_TIMESTAMP),
('crystal_edwards', 'crystal.e@email.com', '$2a$10$ukhKBrdof1adF9ly8VQKUOn/Ccv4vIFPOeSVA4nTZhqU58.u8HeQe', true, CURRENT_TIMESTAMP),
('alexander_collins', 'alexander.c@email.com', '$2a$10$ukhKBrdof1adF9ly8VQKUOn/Ccv4vIFPOeSVA4nTZhqU58.u8HeQe', true, CURRENT_TIMESTAMP),
('tiffany_stewart', 'tiffany.s@email.com', '$2a$10$ukhKBrdof1adF9ly8VQKUOn/Ccv4vIFPOeSVA4nTZhqU58.u8HeQe', true, CURRENT_TIMESTAMP),
('jose_sanchez', 'jose.s@email.com', '$2a$10$ukhKBrdof1adF9ly8VQKUOn/Ccv4vIFPOeSVA4nTZhqU58.u8HeQe', true, CURRENT_TIMESTAMP),
('heather_morris', 'heather.m@email.com', '$2a$10$ukhKBrdof1adF9ly8VQKUOn/Ccv4vIFPOeSVA4nTZhqU58.u8HeQe', true, CURRENT_TIMESTAMP),
('carlos_reed', 'carlos.r@email.com', '$2a$10$ukhKBrdof1adF9ly8VQKUOn/Ccv4vIFPOeSVA4nTZhqU58.u8HeQe', true, CURRENT_TIMESTAMP),
('denise_cook', 'denise.c@email.com', '$2a$10$ukhKBrdof1adF9ly8VQKUOn/Ccv4vIFPOeSVA4nTZhqU58.u8HeQe', true, CURRENT_TIMESTAMP),
('eric_morgan', 'eric.m@email.com', '$2a$10$ukhKBrdof1adF9ly8VQKUOn/Ccv4vIFPOeSVA4nTZhqU58.u8HeQe', true, CURRENT_TIMESTAMP),
('shannon_bell', 'shannon.b@email.com', '$2a$10$ukhKBrdof1adF9ly8VQKUOn/Ccv4vIFPOeSVA4nTZhqU58.u8HeQe', true, CURRENT_TIMESTAMP),
('jeremy_murphy', 'jeremy.m@email.com', '$2a$10$ukhKBrdof1adF9ly8VQKUOn/Ccv4vIFPOeSVA4nTZhqU58.u8HeQe', true, CURRENT_TIMESTAMP),
('kathryn_bailey', 'kathryn.b@email.com', '$2a$10$ukhKBrdof1adF9ly8VQKUOn/Ccv4vIFPOeSVA4nTZhqU58.u8HeQe', true, CURRENT_TIMESTAMP),
('scott_rivera', 'scott.r@email.com', '$2a$10$ukhKBrdof1adF9ly8VQKUOn/Ccv4vIFPOeSVA4nTZhqU58.u8HeQe', true, CURRENT_TIMESTAMP),
('vanessa_cooper', 'vanessa.c@email.com', '$2a$10$ukhKBrdof1adF9ly8VQKUOn/Ccv4vIFPOeSVA4nTZhqU58.u8HeQe', true, CURRENT_TIMESTAMP);

INSERT INTO customer_profiles (customer_id, firstname, lastname, phone, address)
SELECT 
    id,
    SPLIT_PART(username, '_', 1) as firstname,
    SPLIT_PART(username, '_', 2) as lastname,
    '+254' || LPAD(FLOOR(RANDOM() * 900000000 + 100000000)::text, 9, '0') as phone,
    CASE 
        WHEN RANDOM() > 0.7 THEN 'Nairobi, Kenya'
        WHEN RANDOM() > 0.4 THEN 'Mombasa, Kenya' 
        ELSE 'Kisumu, Kenya'
    END as address
FROM customers;

INSERT INTO reviews (customer_id, product_id, rating, comment, created_at)
SELECT 
    c.id as customer_id,
    p.id as product_id,
    ROUND((2.5 + RANDOM() * 2.5) * 2) / 2.0 as rating, -- 2.5 to 5.0, rounded to nearest 0.5
    CASE 
        WHEN RANDOM() > 0.5 THEN 
            CASE FLOOR(RANDOM() * 5)
                WHEN 0 THEN 'Great product! Highly recommend.'
                WHEN 1 THEN 'Good quality for the price.'
                WHEN 2 THEN 'Works as expected, satisfied with purchase.'
                WHEN 3 THEN 'Decent product but could be better.'
                ELSE 'Not bad, does the job.'
            END
        ELSE NULL
    END as comment,
    CURRENT_TIMESTAMP - (RANDOM() * INTERVAL '90 days') as created_at
FROM customers c
CROSS JOIN products p
WHERE RANDOM() > 0.95; -- About 5% of customer-product combinations have reviews


INSERT INTO wishlist_items (customer_id, product_id, created_at)
SELECT 
    c.id as customer_id,
    p.id as product_id,
    CURRENT_TIMESTAMP - (RANDOM() * INTERVAL '180 days') as created_at
FROM customers c
CROSS JOIN products p
WHERE RANDOM() > 0.75  -- ~250% of customer-product pairs for more wishlist entries
AND c.is_active = TRUE; 

-- Insert Customer Page Views (lots of interaction data)
INSERT INTO customer_page_views (
    customer_id, 
    product_id, 
    images_viewed_count, 
    bounce_rate, 
    time_spent_on_reviews, 
    time_spent_on_images, 
    total_time_spent_on_product_page, 
    created_at, 
    updated_at
)
SELECT 
    c.id as customer_id,
    p.id as product_id,
    FLOOR(RANDOM() * 15 + 1)::integer as images_viewed_count, -- 1-15 images viewed
    CASE WHEN RANDOM() > 0.8 THEN TRUE ELSE FALSE END as bounce_rate,
    FLOOR(RANDOM() * 180 + 20)::integer as time_spent_on_reviews,       -- 20-200 seconds
    FLOOR(RANDOM() * 240 + 30)::integer as time_spent_on_images,        -- 30-270 seconds
    FLOOR(RANDOM() * 600 + 60)::integer as total_time_spent_on_product_page,  -- 60-660 seconds
    CURRENT_TIMESTAMP - (RANDOM() * INTERVAL '30 days') as created_at,
    CURRENT_TIMESTAMP - (RANDOM() * INTERVAL '30 days') as updated_at
FROM customers c
CROSS JOIN products p;

-- Insert search queries
INSERT INTO customer_search_queries (customer_id, query, created_at)
SELECT 
    c.id as customer_id,
    p.name AS query,  -- Use product name directly for exact matching
    CURRENT_TIMESTAMP - (RANDOM() * INTERVAL '30 days') as created_at
FROM customers c
CROSS JOIN products p
CROSS JOIN generate_series(1, FLOOR(RANDOM() * 10 + 1)::INTEGER)  -- 1-10 searches per pair
WHERE RANDOM() > 0.6  -- ~40% of customer-product pairs
  AND c.is_active = TRUE;

-- Insert clicks for search queries
INSERT INTO customer_search_clicks (customer_id, search_id, product_id, created_at)
SELECT 
    csq.customer_id,
    csq.id as search_id,
    p.id as product_id,
    csq.created_at + (RANDOM() * INTERVAL '1 hour') as created_at
FROM customer_search_queries csq
JOIN products p ON RANDOM() > 0.97 -- ~3% of products per search
WHERE RANDOM() > 0.5; -- ~50% of searches have clicks

-- Insert cart items
INSERT INTO cart_items (customer_id, product_id, quantity, is_processed, added_at, updated_at)
SELECT 
    c.id as customer_id,
    p.id as product_id,
    FLOOR(RANDOM() * 3 + 1)::integer as quantity,
    CASE WHEN RANDOM() > 0.8 THEN true ELSE false END as is_processed,
    CURRENT_TIMESTAMP - (RANDOM() * INTERVAL '7 days') as added_at,
    CURRENT_TIMESTAMP - (RANDOM() * INTERVAL '7 days') as updated_at
FROM customers c
CROSS JOIN products p
WHERE RANDOM() > 0.95;

-- Insert orders
INSERT INTO orders (customer_id, status, subtotal_before_discount, total_discount_amount, total_amount, created_at, updated_at)
SELECT 
    c.id as customer_id,
    CASE 
        WHEN RANDOM() > 0.05 THEN 'completed'  -- 95% completed
        WHEN RANDOM() > 0.025 THEN 'pending'
        ELSE 'cancelled'
    END AS status,
    ROUND((RANDOM() * 800 + 50)::numeric, 2) as subtotal_before_discount,
    ROUND((RANDOM() * 50)::numeric, 2) as total_discount_amount,
    ROUND((RANDOM() * 800 + 50)::numeric, 2) as total_amount,
    CURRENT_TIMESTAMP - (RANDOM() * INTERVAL '90 days') as created_at,
    CURRENT_TIMESTAMP - (RANDOM() * INTERVAL '90 days') as updated_at
FROM customers c
CROSS JOIN generate_series(1, FLOOR(RANDOM() * 5 + 3)::INTEGER)  -- 3-7 orders per customer
WHERE c.is_active = TRUE;

-- Insert single order items (no bundle discount)
WITH order_product_combinations AS (
    SELECT 
        o.id as order_id,
        p.id as product_id,
        pp.base_price,
        o.created_at,
        ROW_NUMBER() OVER (PARTITION BY o.id ORDER BY RANDOM()) as item_rank
    FROM orders o
    CROSS JOIN products p
    JOIN product_pricing pp ON p.id = pp.product_id
    WHERE RANDOM() > 0.5  -- Higher probability for more variety
)
INSERT INTO order_items (order_id, product_id, quantity, unit_price, original_unit_price, discount_id, discount_amount, line_total, created_at)
SELECT 
    order_id,
    product_id,
    FLOOR(RANDOM() * 5 + 1)::integer as quantity,
    base_price as unit_price,
    base_price as original_unit_price,
    NULL as discount_id,
    CASE WHEN RANDOM() > 0.8 THEN ROUND((RANDOM() * 10 + 5)::numeric, 2) ELSE 0 END as discount_amount,
    (base_price * FLOOR(RANDOM() * 3 + 1)::integer) - 
        CASE WHEN RANDOM() > 0.8 THEN ROUND((RANDOM() * 10 + 5)::numeric, 2) ELSE 0 END as line_total,
    created_at
FROM order_product_combinations
WHERE item_rank <= (2 + FLOOR(RANDOM() * 3))::integer  -- Each order gets 2-4 items
ORDER BY order_id, product_id;

-- Insert payments
INSERT INTO payments (order_id, payment_method, amount, status, transaction_id, created_at, updated_at)
SELECT 
    o.id as order_id,
    CASE FLOOR(RANDOM() * 4)
        WHEN 0 THEN 'mpesa'
        WHEN 1 THEN 'credit_card'
        WHEN 2 THEN 'bank_transfer'
        ELSE 'paypal'
    END as payment_method,
    o.total_amount,
    CASE 
        WHEN o.status = 'completed' THEN 'completed'
        WHEN o.status = 'cancelled' THEN 'failed'
        ELSE 'pending'
    END as status,
    'TXN' || LPAD(FLOOR(RANDOM() * 999999999)::text, 9, '0') as transaction_id,
    o.created_at + INTERVAL '1 hour',
    o.created_at + INTERVAL '1 hour'
FROM orders o;

-- Insert sales (single order items only, for simplicity)
INSERT INTO sales (
    order_id, product_id, sale_type, quantity, unit_price, discount_applied, discount_amount, final_unit_price, line_total, discount_data, created_at
)
SELECT 
    oi.order_id,
    oi.product_id,
    'single' as sale_type,
    oi.quantity,
    oi.unit_price,
    CASE WHEN oi.discount_amount > 0 THEN TRUE ELSE FALSE END as discount_applied,
    oi.discount_amount,
    oi.unit_price - (oi.discount_amount / NULLIF(oi.quantity, 0)),
    oi.line_total,
    CASE WHEN oi.discount_amount > 0 THEN jsonb_build_object('discount_amount', oi.discount_amount) ELSE '{}'::jsonb END,
    oi.created_at
FROM order_items oi
JOIN orders o ON oi.order_id = o.id
WHERE o.status = 'completed';

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
TRUNCATE TABLE
    sales,
    payments,
    order_items,
    orders,
    cart_items,
    customer_search_clicks,
    customer_search_queries,
    customer_page_views,
    wishlist_items,
    reviews,
    customer_profiles,
    customers,
    admins,
    stocks,
    product_metrics,
    product_pricing,
    product_images,
    products,
    categories,
    brands
RESTART IDENTITY CASCADE;
-- +goose StatementEnd
