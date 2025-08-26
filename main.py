from dotenv import load_dotenv
from flask import Flask, request, jsonify
from flask_cors import CORS
import os 
from sqlalchemy import create_engine, text
from crawling.serp import RateLimitedSERPScraper
from crawling.models import SERPResult, PriceRecommendation
from datetime import datetime, timedelta
import psycopg2
from psycopg2.extras import RealDictCursor
import pandas as pd
import numpy as np
from statsmodels.tsa.arima.model import ARIMA
from mlxtend.frequent_patterns import apriori, association_rules
from mlxtend.preprocessing import TransactionEncoder
import warnings
warnings.filterwarnings('ignore')

load_dotenv()

database_url = os.getenv("DB_URL")
if not database_url:
    raise ValueError("Database URL env var is not set")

# Use SQLAlchemy engine for connection pooling and management
engine = create_engine(database_url)

app = Flask(__name__)
CORS(app)

@app.route('/crawl/<int:product_id>', methods=['POST'])
def crawl_serp(product_id):
    """Crawl SERP for a specific product and save with product_id"""
    try:
        # Step 1: Fetch the product name from the database
        with engine.connect() as conn:
            product_record = conn.execute(
                text("SELECT name FROM products WHERE id = :id"),
                {"id": product_id}
            ).fetchone()

        if not product_record:
            return jsonify({'success': False, 'error': f'Product with id {product_id} not found'}), 404
        
        product_name = product_record[0]
        max_results = request.json.get('max_results', 10) if request.json else 10

        # Step 2: Scrape SERP (this is a long I/O operation, done outside the DB transaction)
        scraper = RateLimitedSERPScraper(min_delay=5, max_delay=10)
        serp_results = scraper.scrape_product_prices(product_id, product_name, max_results)

        if not serp_results:
            return jsonify({'success': False, 'error': 'No results found during scraping'}), 404

        # Step 3: Analyze the prices from the scraped data
        price_analysis = scraper.analyse_prices(serp_results)

        # Step 4: Save scrape results and analysis in a single atomic transaction
        with engine.connect() as conn:
            with conn.begin() as transaction:
                try:
                    # Save price recommendation and get its ID
                    price_rec = PriceRecommendation(
                        product_id=product_id,
                        median_price=price_analysis.get('median_price'),
                        min_price=price_analysis.get('min_price'),
                        max_price=price_analysis.get('max_price'),
                        created_at=datetime.now()
                    )
                    price_rec_result = conn.execute(text("""
                        INSERT INTO price_recommendations (product_id, median_price, min_price, max_price, created_at)
                        VALUES (:product_id, :median_price, :min_price, :max_price, :created_at)
                        RETURNING id
                    """), {
                        "product_id": price_rec.product_id,
                        "median_price": price_rec.median_price,
                        "min_price": price_rec.min_price,
                        "max_price": price_rec.max_price,
                        "created_at": price_rec.created_at
                    })
                    price_rec_row = price_rec_result.fetchone()
                    if price_rec_row is None:
                        transaction.rollback()
                        return jsonify({'success': False, 'error': 'Failed to insert price recommendation'}), 500
                    price_rec_id = price_rec_row[0]

                    for result_dict in serp_results:
                        # Parse the datetime string back to datetime object
                        scraped_at = datetime.fromisoformat(result_dict['scraped_at'])
                        
                        # Insert SERP result directly from dict
                        conn.execute(text("""
                            INSERT INTO serp_results (product_id, price_recommendation_id, title, snippet, link, source, extracted_price, search_query, scraped_at)
                            VALUES (:product_id, :price_recommendation_id, :title, :snippet, :link, :source, :extracted_price, :search_query, :scraped_at)
                        """), {
                            "product_id": result_dict['product_id'],
                            "price_recommendation_id": price_rec_id,
                            "title": result_dict['title'],
                            "snippet": result_dict['snippet'],
                            "link": result_dict['link'],
                            "source": result_dict['source'],
                            "extracted_price": result_dict['extracted_price'],
                            "search_query": result_dict['search_query'],
                            "scraped_at": scraped_at
                        })

                    transaction.commit()
                except Exception as db_error:
                    transaction.rollback()
                    print(f"Database error: {db_error}")
                    raise db_error
                
        # Step 5: Return a full success response to the frontend
        return jsonify({
            'success': True,
            'total_results': len(serp_results),
            'price_analysis': price_analysis
        })
        
    except Exception as e:
        return jsonify({'success': False, 'error': str(e)}), 500
    
@app.route('/analytics/arima', methods=['POST'])
def perform_arima_analysis():
    """Perform ARIMA analysis on sales to determine low stock or fast velocity"""
    try:
        # Get parameters from request
        data = request.json or {}
        forecast_dats = data.get('forecast_days', 30)
        min_data_points = data.get('min_data_points', 10)

        results = {
            'success': True,
            'products_analyzed': 0,
            'products_skipped': 0,
            'errors': []
        }

        with engine.connect() as conn: 
            products_query = text("""
                SELECT 
                    p.id,
                    p.name,
                    COUNT(s.id) as sales_count
                FROM products p
                LEFT JOIN sales s ON p.id = s.product_id
                WHERE p.is_available = true
                GROUP BY p.id, p.name
                HAVING COUNT(s.id) >= :min_data_points
                ORDER BY p.id
            """)

            products = conn.execute(products_query, {"min_data_points": min_data_points}).fetchall()

            for product in products:
                try:
                    product_id = product[0]
                    product_name = product[1]
                    
                    # Get daily sales data for the product
                    sales_query = text("""
                        SELECT 
                            DATE(created_at) as sale_date,
                            SUM(quantity) as daily_quantity,
                            SUM(line_total) as daily_revenue
                        FROM sales 
                        WHERE product_id = :product_id 
                        ORDER BY DATE(created_at)
                    """)
                    
                    sales_data = conn.execute(sales_query, {"product_id": product_id}).fetchall()
                    
                    if len(sales_data) < min_data_points:
                        results['products_skipped'] += 1
                        continue
                    
                    # Convert to DataFrame for analysis
                    df = pd.DataFrame(sales_data, columns=['date', 'quantity', 'revenue'])
                    df['date'] = pd.to_datetime(df['date'])
                    df = df.set_index('date')
                    
                    # Fill missing dates with 0 sales
                    df = df.asfreq('D', fill_value=0)
                    
                    # Perform ARIMA on sales velocity (quantity)
                    try:
                        # Auto-determine ARIMA order (simple approach)
                        model = ARIMA(df['quantity'], order=(1, 1, 1))
                        fitted_model = model.fit()
                        
                        # Generate forecasts
                        forecast = fitted_model.forecast(steps=forecast_days)
                        confidence_intervals = fitted_model.get_forecast(steps=forecast_days).conf_int()
                        
                        # Save predictions to database
                        with conn.begin() as transaction:
                            for i, (pred_value, conf_int) in enumerate(zip(forecast, confidence_intervals.values)):
                                prediction_date = datetime.now().date() + timedelta(days=i+1)
                                
                                # Insert prediction
                                conn.execute(text("""
                                    INSERT INTO arima_predictions 
                                    (product_id, prediction_type, predicted_value, confidence_interval, prediction_date)
                                    VALUES (:product_id, :prediction_type, :predicted_value, :confidence_interval, :prediction_date)
                                    ON CONFLICT (product_id, prediction_type, prediction_date) 
                                    DO UPDATE SET 
                                        predicted_value = EXCLUDED.predicted_value,
                                        confidence_interval = EXCLUDED.confidence_interval,
                                        created_at = CURRENT_TIMESTAMP
                                """), {
                                    "product_id": product_id,
                                    "prediction_type": "sales_velocity",
                                    "predicted_value": float(pred_value),
                                    "confidence_interval": {
                                        "lower": float(conf_int[0]),
                                        "upper": float(conf_int[1])
                                    },
                                    "prediction_date": prediction_date
                                })
                            
                            transaction.commit()
                            results['predictions_saved'] += forecast_days
                    
                    except Exception as arima_error:
                        results['errors'].append(f"ARIMA failed for product {product_id}: {str(arima_error)}")
                        results['products_skipped'] += 1
                        continue
                    
                    results['products_analyzed'] += 1
                    
                except Exception as product_error:
                    results['errors'].append(f"Error processing product {product_id}: {str(product_error)}")
                    results['products_skipped'] += 1
                    continue
        
        return jsonify(results)
    except Exception as e:
        return jsonify({
            'success': False, 
            'error': str(e),
            'products_analyzed': results.get('products_analyzed', 0),
            'products_skipped': results.get('products_skipped', 0)
        }), 500
    
"""
    Basket Affinity
    Analyse all sales from single order items
    Determine which products are sold together
"""
@app.route('/analytics/basket-affinity', methods=['POST'])
def perform_basket_affinity_analysis():
    """Perform market basket analysis on all sales data"""
    try:
        # Get parameters from request
        data = request.json or {}
        min_support = data.get('min_support', 0.01)  # 1%
        min_confidence = data.get('min_confidence', 0.5)  # 50%
        min_lift = data.get('min_lift', 1.0)
        
        results = {
            'success': True,
            'transactions_processed': 0,
            'frequent_itemsets_found': 0,
            'association_rules_found': 0,
            'rules_saved': 0,
            'errors': []
        }
        
        with engine.connect() as conn:
            # Get transaction data (orders with multiple items)
            transactions_query = text("""
                WITH order_products AS (
                    -- Single product orders
                    SELECT 
                        oi.order_id,
                        oi.product_id,
                        p.name as product_name
                    FROM order_items oi
                    JOIN products p ON oi.product_id = p.id
                    JOIN orders o ON oi.order_id = o.id
                    WHERE o.status = 'completed'
                )
                SELECT 
                    order_id,
                    ARRAY_AGG(product_id ORDER BY product_id) as product_ids,
                    ARRAY_AGG(product_name ORDER BY product_id) as product_names
                FROM order_products
                GROUP BY order_id
                HAVING COUNT(DISTINCT product_id) > 1  -- Only multi-item transactions
                ORDER BY order_id
            """)
            
            transactions = conn.execute(transactions_query).fetchall()
            results['transactions_processed'] = len(transactions)
            
            if len(transactions) < 10:
                return jsonify({
                    'success': False,
                    'error': 'Insufficient transaction data for basket analysis (need at least 10 multi-item transactions)',
                    'transactions_found': len(transactions)
                })
            
            # Prepare transaction data for mlxtend
            transaction_list = []
            for transaction in transactions:
                # Convert product IDs to strings for better handling
                product_ids = [str(pid) for pid in transaction[1]]
                transaction_list.append(product_ids)
            
            # Create binary matrix using TransactionEncoder
            te = TransactionEncoder()
            te_array = te.fit(transaction_list).transform(transaction_list)
            df_transactions = pd.DataFrame(te_array, columns=te.columns_)
            
            # Find frequent itemsets
            frequent_itemsets = apriori(df_transactions, min_support=min_support, use_colnames=True)
            results['frequent_itemsets_found'] = len(frequent_itemsets)
            
            if len(frequent_itemsets) == 0:
                return jsonify({
                    'success': False,
                    'error': f'No frequent itemsets found with min_support={min_support}. Try lowering the threshold.',
                    'transactions_processed': results['transactions_processed']
                })
            
            # Generate association rules
            rules = association_rules(
                frequent_itemsets, 
                metric="confidence", 
                min_threshold=min_confidence
            )
            
            # Filter by lift
            rules = rules[rules['lift'] >= min_lift]
            results['association_rules_found'] = len(rules)
            
            if len(rules) == 0:
                return jsonify({
                    'success': False,
                    'error': f'No association rules found with confidence>={min_confidence} and lift>={min_lift}',
                    'frequent_itemsets_found': results['frequent_itemsets_found']
                })
            
            # Save rules to database
            with conn.begin() as transaction:
                # Clear existing affinity rules
                conn.execute(text("DELETE FROM basket_affinity WHERE last_calculated < NOW() - INTERVAL '30 days'"))
                
                for _, rule in rules.iterrows():
                    # Convert frozensets to sorted lists for consistent storage
                    antecedents = sorted([int(x) for x in rule['antecedents']])
                    consequents = sorted([int(x) for x in rule['consequents']])
                    all_products = sorted(antecedents + consequents)
                    
                    # Calculate transaction count for this rule
                    rule_transaction_count = int(rule['support'] * len(transaction_list))
                    
                    try:
                        conn.execute(text("""
                            INSERT INTO basket_affinity 
                            (product_ids, support, confidence, lift, transaction_count, last_calculated)
                            VALUES (:product_ids, :support, :confidence, :lift, :transaction_count, NOW())
                            ON CONFLICT (product_ids) 
                            DO UPDATE SET
                                support = EXCLUDED.support,
                                confidence = EXCLUDED.confidence,
                                lift = EXCLUDED.lift,
                                transaction_count = EXCLUDED.transaction_count,
                                last_calculated = NOW()
                        """), {
                            "product_ids": all_products,
                            "support": float(rule['support']),
                            "confidence": float(rule['confidence']),
                            "lift": float(rule['lift']),
                            "transaction_count": rule_transaction_count
                        })
                        results['rules_saved'] += 1
                        
                    except Exception as rule_error:
                        results['errors'].append(f"Failed to save rule {antecedents} -> {consequents}: {str(rule_error)}")
                        continue
                
                transaction.commit()
        
        return jsonify(results)
        
    except Exception as e:
        return jsonify({
            'success': False, 
            'error': str(e),
            'transactions_processed': results.get('transactions_processed', 0)
        }), 500



if __name__ == "__main__":
    app.run(debug=True, port=5872)