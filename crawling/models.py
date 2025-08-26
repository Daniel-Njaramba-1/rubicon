from dataclasses import dataclass, field
from datetime import datetime
from typing import Optional, List

@dataclass
class PriceRecommendation:
    """Model for price recommendation based on SERP analysis."""
    product_id: int
    median_price: Optional[float]
    min_price: Optional[float]
    max_price: Optional[float]
    created_at: datetime
    id: Optional[int] = None

@dataclass
class SERPResult:
    """Model for a single SERP search result."""
    product_id: int
    title: str
    link: str
    snippet: str
    source: str
    search_query: str
    scraped_at: datetime 
    extracted_price: Optional[float]
    price_recommendation_id: Optional[int] = None # Set after recommendation is saved
    id: Optional[int] = None