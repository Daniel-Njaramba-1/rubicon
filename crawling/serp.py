import time
import random
import re
from datetime import datetime, timedelta
from typing import List, Dict, Optional
from playwright.sync_api import sync_playwright
from bs4 import BeautifulSoup
import statistics
from urllib.parse import urlparse
from crawling.models import SERPResult, PriceRecommendation
from crawling.extractor import EnhancedPriceExtractor

class RateLimitedSERPScraper:
    def __init__(self, min_delay=5, max_delay=15, max_requests_per_hour=20):
        self.min_delay = min_delay
        self.max_delay = max_delay
        self.max_requests_per_hour = max_requests_per_hour
        self.request_times = []
        self.user_agents = [
            'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36',
            'Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36',
            'Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36'
        ]
    
    def _can_make_request(self) -> bool:
        """Check if we can make a request based on rate limits"""
        now = datetime.now()
        hour_ago = now - timedelta(hours=1)
        
        # Remove old requests
        self.request_times = [t for t in self.request_times if t > hour_ago]
        
        return len(self.request_times) < self.max_requests_per_hour
    
    def _wait_for_rate_limit(self):
        """Wait with random delay to avoid detection"""
        delay = random.uniform(self.min_delay, self.max_delay)
        print(f"Waiting {delay:.2f} seconds...")
        time.sleep(delay)
    
    def _extract_price_from_text(self, text: str) -> Optional[float]:
        """Extract price from text using regex patterns for Kenyan prices"""
        if not text:
            return None
        
        # Patterns for Kenyan prices (KSh, Ksh, KES)
        patterns = [
            r'KSh?\s*([0-9,]+(?:\.[0-9]{2})?)',
            r'KES\s*([0-9,]+(?:\.[0-9]{2})?)',
            r'Ksh\s*([0-9,]+(?:\.[0-9]{2})?)',
            r'([0-9,]+(?:\.[0-9]{2})?)\s*KSh?',
            r'([0-9,]+(?:\.[0-9]{2})?)\s*KES',
            r'Price:\s*([0-9,]+(?:\.[0-9]{2})?)',
        ]
        
        for pattern in patterns:
            matches = re.findall(pattern, text, re.IGNORECASE)
            if matches:
                try:
                    # Remove commas and convert to float
                    price_str = matches[0].replace(',', '')
                    return float(price_str)
                except ValueError:
                    continue
        
        return None
    
    def _extract_price_from_text_enhanced(self, text: str, title: str = "") -> Optional[Dict]:
        """Enhanced price extraction method using NLTK and improved patterns"""
        
        extractor = EnhancedPriceExtractor()
        result = extractor.extract_prices_with_context(text, title)
        
        if result['best_price_estimate']:
            return {
                'price': result['best_price_estimate'],
                'confidence': result['confidence_score'],
                'all_prices_found': result['extracted_prices'],
                'price_ranges_found': result['price_ranges'],
                'extraction_method': 'enhanced_nltk'
            }
        
        # Fallback to original method if enhanced fails
        original_price = self._extract_price_from_text(text)
        if original_price:
            return {
                'price': original_price,
                'confidence': 0.5,
                'all_prices_found': [original_price],
                'price_ranges_found': [],
                'extraction_method': 'regex_fallback'
            }
        
        return None
    
    def _extract_prices_from_multiple_elements(self, result_element) -> List[Dict]:
        """Extract prices from multiple div elements and spans"""
        prices_found = []
        
        # Extended selectors for price-containing elements
        price_selectors = [
            '.kb0PBd',  # Your specific example
            '.mYIYQe',  # Another class from your example
            '.LI0TWe',  # Price span class
            '[data-snf]',  # Data attributes that might contain prices
            '[data-sncf]',
            '.price',
            '.cost',
            '.amount',
            '[class*="price"]',
            '[class*="cost"]',
            '[class*="amount"]',
            'span[class*="price"]',
            'div[class*="price"]'
        ]
        
        # Extract text from multiple elements
        text_sources = []
        
        # Get main title and snippet
        title_elem = (result_element.select_one('h3') or 
                    result_element.select_one('h2') or 
                    result_element.select_one('[role="heading"]'))
        title = title_elem.get_text().strip() if title_elem else ""
        
        snippet_elem = (result_element.select_one('.VwiC3b') or 
                    result_element.select_one('.s') or 
                    result_element.select_one('[data-sncf]') or
                    result_element.select_one('.st'))
        snippet = snippet_elem.get_text().strip() if snippet_elem else ""
        
        text_sources.append(('main', f"{title} {snippet}"))
        
        # Look for price-specific elements
        for selector in price_selectors:
            price_elements = result_element.select(selector)
            for elem in price_elements:
                text = elem.get_text().strip()
                if text and any(currency in text.lower() for currency in ['ksh', 'kes', 'price', 'cost']):
                    text_sources.append((selector, text))
        
        # Extract prices from all text sources
        for source_type, text in text_sources:
            if text:
                price_result = self._extract_price_from_text_enhanced(text, title)
                if price_result:
                    price_result['source_element'] = source_type
                    price_result['source_text'] = text[:100] + "..." if len(text) > 100 else text
                    prices_found.append(price_result)
        
        return prices_found
    


    def scrape_product_prices(self, product_id: int, product_name: str, max_results: int = 20) -> List[Dict]:
        """Scrape product prices from Google SERP"""
        if not self._can_make_request():
            print("Rate limit exceeded. Please wait before making more requests.")
            return []
        
        # Add Kenya-specific search terms
        query = f'"{product_name}" price in Kenya'
        url = f"https://www.google.com/search?q={query.replace(' ', '+')}"
        
        results: List[SERPResult] = []
        
        with sync_playwright() as p:
            browser = p.chromium.launch(
                headless=True,  # Use headless for production
                args=[
                    '--no-sandbox',
                    '--disable-blink-features=AutomationControlled',
                    '--disable-dev-shm-usage',
                    '--no-first-run',
                    '--disable-default-apps'
                ]
            )
            
            page = browser.new_page()
            page.set_extra_http_headers({
                'User-Agent': random.choice(self.user_agents),
                'Accept-Language': 'en-US,en;q=0.9',
                'Accept': 'text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8',
                'DNT': '1',
                'Connection': 'keep-alive',
                'Upgrade-Insecure-Requests': '1',
            })
            
            try:
                print(f"Searching for: {product_name}")
                page.goto(url, wait_until='networkidle', timeout=30000)
                
                # Random wait to mimic human behavior
                time.sleep(random.uniform(2, 5))
                
                html = page.content()
                self.request_times.append(datetime.now())
                
            except Exception as e:
                print(f"Error loading page: {e}")
                return []
            finally:
                browser.close()

        soup = BeautifulSoup(html, "lxml")
        
        # Multiple selectors for different result types
        selectors = [
            'div.g',
            'div[data-hveid]',
            '.tF2Cxc',
            '.g',
            '[data-result-index]'
        ]
        
        for selector in selectors:
            search_results = soup.select(selector)
            if search_results:
                print(f"Found {len(search_results)} results using selector: {selector}")
                
                count = 0
                for result in search_results:
                    if count >= max_results:
                        break
                    
                    # Extract title
                    title_elem = (result.select_one('h3') or 
                                result.select_one('h2') or 
                                result.select_one('[role="heading"]'))
                    
                    # Extract snippet/description
                    snippet_elem = (result.select_one('.VwiC3b') or 
                                  result.select_one('.s') or 
                                  result.select_one('[data-sncf]') or
                                  result.select_one('.st'))
                    
                    # Extract link
                    link_elem = result.select_one('a[href]')
                    
                    if title_elem:
                        title = title_elem.get_text().strip()
                        snippet = snippet_elem.get_text().strip() if snippet_elem else ""
                        link = link_elem.get('href') if link_elem else ""
                        # Ensure link is a string
                        if link is None:
                            link = ""
                        else:
                            link = str(link)
                        
                        # Extract price from title and snippet
                        combined_text = f"{title} {snippet}"
                        extracted_price = self._extract_price_from_text(combined_text)
                        
                        # Determine source website from link
                        source = "unknown"
                        if link:
                            try:
                                parsed_url = urlparse(str(link))
                                source = parsed_url.netloc
                            except:
                                source = "unknown"
                        
                        result_obj = SERPResult(
                            product_id=product_id,
                            title=title,
                            snippet=snippet,
                            link=link,
                            source=source,
                            extracted_price=extracted_price,
                            scraped_at=datetime.now(),
                            search_query=product_name
                        )
                        
                        results.append(result_obj)
                        count += 1
                
                break
        
        # Wait before next request
        self._wait_for_rate_limit()
        
         # Convert SERPResult objects to dictionaries for API compatibility
        results_as_dicts = []
        for result in results:
            results_as_dicts.append({
                'product_id': result.product_id,
                'title': result.title,
                'snippet': result.snippet,
                'link': result.link,
                'source': result.source,
                'extracted_price': result.extracted_price,
                'scraped_at': result.scraped_at.isoformat(),
                'search_query': result.search_query
            })
        
        return results_as_dicts
    
    def scrape_product_prices_enhanced(self, product_id: int, product_name: str, max_results: int = 20) -> List[Dict]:
        """Enhanced scraping with improved price extraction"""
        if not self._can_make_request():
            print("Rate limit exceeded. Please wait before making more requests.")
            return []
        
        # Add Kenya-specific search terms
        query = f'"{product_name}" price in Kenya'
        url = f"https://www.google.com/search?q={query.replace(' ', '+')}"
        
        results = []
        
        with sync_playwright() as p:
            browser = p.chromium.launch(
                headless=True,
                args=[
                    '--no-sandbox',
                    '--disable-blink-features=AutomationControlled',
                    '--disable-dev-shm-usage',
                    '--no-first-run',
                    '--disable-default-apps'
                ]
            )
            
            page = browser.new_page()
            page.set_extra_http_headers({
                'User-Agent': random.choice(self.user_agents),
                'Accept-Language': 'en-US,en;q=0.9',
                'Accept': 'text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8',
                'DNT': '1',
                'Connection': 'keep-alive',
                'Upgrade-Insecure-Requests': '1',
            })
            
            try:
                print(f"Searching for: {product_name}")
                page.goto(url, wait_until='networkidle', timeout=30000)
                time.sleep(random.uniform(2, 5))
                html = page.content()
                self.request_times.append(datetime.now())
                
            except Exception as e:
                print(f"Error loading page: {e}")
                return []
            finally:
                browser.close()

        soup = BeautifulSoup(html, "lxml")
        
        selectors = [
            'div.g',
            'div[data-hveid]',
            '.tF2Cxc',
            '.g',
            '[data-result-index]'
        ]
        
        for selector in selectors:
            search_results = soup.select(selector)
            if search_results:
                print(f"Found {len(search_results)} results using selector: {selector}")
                
                count = 0
                for result in search_results:
                    if count >= max_results:
                        break
                    
                    # Extract basic info
                    title_elem = (result.select_one('h3') or 
                                result.select_one('h2') or 
                                result.select_one('[role="heading"]'))
                    
                    snippet_elem = (result.select_one('.VwiC3b') or 
                                result.select_one('.s') or 
                                result.select_one('[data-sncf]') or
                                result.select_one('.st'))
                    
                    link_elem = result.select_one('a[href]')
                    
                    if title_elem:
                        title = title_elem.get_text().strip()
                        snippet = snippet_elem.get_text().strip() if snippet_elem else ""
                        link = str(link_elem.get('href')) if link_elem else ""
                        
                        # Extract prices using enhanced method
                        prices_found = self._extract_prices_from_multiple_elements(result)
                        
                        # Determine source website
                        source = "unknown"
                        if link:
                            try:
                                parsed_url = urlparse(link)
                                source = parsed_url.netloc
                            except:
                                source = "unknown"
                        
                        # Choose best price from all found prices
                        best_price = None
                        price_confidence = 0
                        price_details = []
                        
                        if prices_found:
                            # Sort by confidence and choose the best one
                            prices_found.sort(key=lambda x: x['confidence'], reverse=True)
                            best_price = prices_found[0]['price']
                            price_confidence = prices_found[0]['confidence']
                            price_details = prices_found
                        
                        result_obj = {
                            'product_id': product_id,
                            'title': title,
                            'snippet': snippet,
                            'link': link,
                            'source': source,
                            'extracted_price': best_price,
                            'price_confidence': price_confidence,
                            'all_price_data': price_details,
                            'scraped_at': datetime.now().isoformat(),
                            'search_query': product_name
                        }
                        
                        results.append(result_obj)
                        count += 1
                
                break
        
        self._wait_for_rate_limit()
        return results


    def analyse_prices(self, price_data: List[Dict]) -> Dict:
        """Get min, max and median from extracted prices"""
        # Filter out None prices and extract valid prices
        # FIXED: Handle both dict and SERPResult object formats
        valid_prices = []
        price_sources = []
        
        for item in price_data:
            if isinstance(item, dict):
                extracted_price = item.get('extracted_price')
                source = item.get('source', 'unknown')
            else:  # SERPResult object
                extracted_price = item.extracted_price
                source = item.source
                
            if extracted_price is not None:
                valid_prices.append(extracted_price)
                price_sources.append(source)
        
        if not valid_prices:
            return {
                'median_price': None,
                'min_price': None,
                'max_price': None,
                'price_count': 0,
                'calculation_method': 'no_valid_prices',
                'price_sources': []
            }
        
        # Calculate statistics
        median_price = statistics.median(valid_prices)
        min_price = min(valid_prices)
        max_price = max(valid_prices)
        n = len(valid_prices)
        
        return {
            'median_price': median_price,
            'min_price': min_price,
            'max_price': max_price,
            'price_count': n,
            'calculation_method': 'median_based',
            'price_sources': list(set(price_sources))
        }
    
    def analyse_prices_enhanced(self, price_data: List[Dict]) -> Dict:
        """Enhanced price analysis with confidence weighting"""
        valid_prices = []
        price_sources = []
        confidence_scores = []
        
        for item in price_data:
            extracted_price = item.get('extracted_price')
            source = item.get('source', 'unknown')
            confidence = item.get('price_confidence', 0.5)
            
            if extracted_price is not None:
                valid_prices.append(extracted_price)
                price_sources.append(source)
                confidence_scores.append(confidence)
        
        if not valid_prices:
            return {
                'median_price': None,
                'min_price': None,
                'max_price': None,
                'weighted_average': None,
                'price_count': 0,
                'average_confidence': 0,
                'high_confidence_count': 0,
                'calculation_method': 'no_valid_prices',
                'price_sources': []
            }
        
        # Calculate statistics
        median_price = statistics.median(valid_prices)
        min_price = min(valid_prices)
        max_price = max(valid_prices)
        
        # Calculate confidence-weighted average
        weighted_sum = sum(price * conf for price, conf in zip(valid_prices, confidence_scores))
        weight_sum = sum(confidence_scores)
        weighted_average = weighted_sum / weight_sum if weight_sum > 0 else median_price
        
        # Count high confidence prices (>0.7)
        high_confidence_count = sum(1 for conf in confidence_scores if conf > 0.7)
        
        return {
            'median_price': median_price,
            'min_price': min_price,
            'max_price': max_price,
            'weighted_average': weighted_average,
            'price_count': len(valid_prices),
            'average_confidence': statistics.mean(confidence_scores),
            'high_confidence_count': high_confidence_count,
            'calculation_method': 'confidence_weighted',
            'price_sources': list(set(price_sources)),
            'individual_confidences': confidence_scores
        }

