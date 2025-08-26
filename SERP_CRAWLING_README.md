# SERP Crawling API

This API crawls Google Search Engine Results Pages (SERP) to extract product prices and provide price recommendations.

## Features

- **Product Name Lookup**: Retrieves product name from database using product ID
- **SERP Scraping**: Crawls Google search results for product prices
- **Price Extraction**: Extracts prices using regex patterns for Kenyan currency (KSh, KES)
- **Price Analysis**: Calculates min, max, and median prices from scraped data
- **Database Storage**: Saves both SERP results and price recommendations to database

## API Endpoint

### POST `/crawl/<product_id>`

Crawls SERP for a specific product and saves the results.

**Parameters:**
- `product_id` (path): The ID of the product to crawl for

**Request Body (optional):**
```json
{
    "max_results": 10
}
```

**Response:**
```json
{
    "success": true,
    "total_results": 8,
    "price_analysis": {
        "median_price": 1500.0,
        "min_price": 1200.0,
        "max_price": 1800.0,
        "price_count": 6,
        "calculation_method": "median_based",
        "price_sources": ["jumia.co.ke", "kilimall.co.ke", "soko.co.ke"]
    }
}
```

## Database Schema

### price_recommendations
- `id`: Primary key
- `product_id`: Foreign key to products table
- `median_price`: Calculated median price
- `min_price`: Minimum price found
- `max_price`: Maximum price found
- `created_at`: Timestamp

### serp_results
- `id`: Primary key
- `product_id`: Foreign key to products table
- `price_recommendation_id`: Foreign key to price_recommendations table
- `title`: Search result title
- `snippet`: Search result snippet
- `link`: Result URL
- `source`: Website domain
- `extracted_price`: Extracted price value
- `search_query`: Original search query
- `scraped_at`: Timestamp

## Setup

1. Install dependencies:
```bash
pip install -r requirements.txt
```

2. Set environment variables:
```bash
export DB_URL="postgresql://username:password@localhost:5432/database_name"
```

3. Run the API:
```bash
python main.py
```

## Testing

Use the provided test script:
```bash
python test_api.py
```

## Rate Limiting

The scraper includes rate limiting to avoid being blocked:
- Minimum delay between requests: 5 seconds
- Maximum delay between requests: 15 seconds
- Maximum requests per hour: 20

## Price Extraction

The system extracts prices using regex patterns for Kenyan currency:
- KSh 1,500
- KES 1500
- Ksh 1,500.00
- 1500 KSh
- Price: 1500

## Error Handling

- Returns 404 if product not found in database
- Returns 404 if no SERP results found
- Returns 500 for other errors with error message 