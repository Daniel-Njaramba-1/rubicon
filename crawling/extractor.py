import re
import nltk
from typing import List, Dict, Optional, Tuple
import statistics
from nltk.tokenize import word_tokenize, sent_tokenize
from nltk.corpus import stopwords
from nltk.tag import pos_tag

# Download required NLTK data (run once)
# nltk.download('punkt')
# nltk.download('averaged_perceptron_tagger')
# nltk.download('stopwords')

class EnhancedPriceExtractor:
    def __init__(self):
        self.stop_words = set(stopwords.words('english'))
        
        # Enhanced regex patterns for Kenyan prices
        self.price_patterns = [
            # Standard format: KSh 116,000.00
            r'KSh?\s*([0-9,]+(?:\.[0-9]{1,2})?)',
            r'KES\s*([0-9,]+(?:\.[0-9]{1,2})?)',
            r'Ksh\s*([0-9,]+(?:\.[0-9]{1,2})?)',
            
            # Reverse format: 116,000 KSh
            r'([0-9,]+(?:\.[0-9]{1,2})?)\s*KSh?',
            r'([0-9,]+(?:\.[0-9]{1,2})?)\s*KES',
            
            # With non-breaking spaces (common in web scraping)
            r'KSh?&nbsp;([0-9,]+(?:\.[0-9]{1,2})?)',
            r'([0-9,]+(?:\.[0-9]{1,2})?)&nbsp;KSh?',
            
            # Generic price patterns
            r'Price:\s*([0-9,]+(?:\.[0-9]{1,2})?)',
            r'Cost:\s*([0-9,]+(?:\.[0-9]{1,2})?)',
            r'From\s*([0-9,]+(?:\.[0-9]{1,2})?)',
        ]
        
        # Range patterns for "from X to Y" or "X to Y"
        self.range_patterns = [
            r'KSh?\s*([0-9,]+(?:\.[0-9]{1,2})?)\s*to\s*KSh?\s*([0-9,]+(?:\.[0-9]{1,2})?)',
            r'KSh?&nbsp;([0-9,]+(?:\.[0-9]{1,2})?)\s*to\s*KSh?&nbsp;([0-9,]+(?:\.[0-9]{1,2})?)',
            r'from\s*KSh?\s*([0-9,]+(?:\.[0-9]{1,2})?)\s*to\s*KSh?\s*([0-9,]+(?:\.[0-9]{1,2})?)',
            r'between\s*KSh?\s*([0-9,]+(?:\.[0-9]{1,2})?)\s*(?:and|to)\s*KSh?\s*([0-9,]+(?:\.[0-9]{1,2})?)',
            r'([0-9,]+(?:\.[0-9]{1,2})?)\s*-\s*([0-9,]+(?:\.[0-9]{1,2})?)\s*KSh?',
        ]
        
        # Context keywords that often appear near prices
        self.price_context_keywords = [
            'price', 'cost', 'buy', 'sell', 'purchase', 'pay', 'payment',
            'cheap', 'expensive', 'affordable', 'budget', 'discount',
            'offer', 'deal', 'sale', 'priced', 'worth', 'value',
            'starting', 'from', 'range', 'between'
        ]
    
    def preprocess_text(self, text: str) -> str:
        """Clean and preprocess text for better extraction"""
        if not text:
            return ""
        
        # Replace HTML entities and normalize spaces
        text = re.sub(r'&nbsp;', ' ', text)
        text = re.sub(r'&amp;', '&', text)
        text = re.sub(r'&lt;', '<', text)
        text = re.sub(r'&gt;', '>', text)
        text = re.sub(r'\s+', ' ', text)
        
        return text.strip()
    
    def extract_price_ranges(self, text: str) -> List[Tuple[float, float]]:
        """Extract price ranges from text (e.g., 'KSh 116,000 to KSh 144,999')"""
        text = self.preprocess_text(text)
        ranges = []
        
        for pattern in self.range_patterns:
            matches = re.findall(pattern, text, re.IGNORECASE)
            for match in matches:
                try:
                    if len(match) == 2:
                        price1 = float(match[0].replace(',', ''))
                        price2 = float(match[1].replace(',', ''))
                        ranges.append((min(price1, price2), max(price1, price2)))
                except ValueError:
                    continue
        
        return ranges
    
    def extract_single_prices(self, text: str) -> List[float]:
        """Extract individual prices from text"""
        text = self.preprocess_text(text)
        prices = []
        
        for pattern in self.price_patterns:
            matches = re.findall(pattern, text, re.IGNORECASE)
            for match in matches:
                try:
                    price = float(match.replace(',', ''))
                    # Filter out unrealistic prices (too small or too large)
                    if 1 <= price <= 10000000:  # Reasonable range for Kenyan prices
                        prices.append(price)
                except ValueError:
                    continue
        
        return list(set(prices))  # Remove duplicates
    
    def analyze_price_context(self, text: str) -> Dict[str, float]:
        """Analyze text context to determine price relevance score"""
        text = self.preprocess_text(text.lower())
        
        # Tokenize and get POS tags
        try:
            tokens = word_tokenize(text)
            pos_tags = pos_tag(tokens)
        except:
            # Fallback if NLTK fails
            tokens = text.split()
            pos_tags = [(token, 'NN') for token in tokens]
        
        context_score = 0
        
        # Check for price-related keywords
        for word, pos in pos_tags:
            if word in self.price_context_keywords:
                context_score += 1
            
            # Boost score for nouns that might be price-related
            if pos in ['NN', 'NNS'] and any(keyword in word for keyword in ['price', 'cost', 'money']):
                context_score += 0.5
        
        # Normalize score
        total_words = len([w for w in tokens if w not in self.stop_words])
        relevance_score = context_score / max(total_words, 1)
        
        return {
            'relevance_score': relevance_score,
            'context_keywords_found': context_score,
            'total_meaningful_words': total_words
        }
    
    def extract_prices_with_context(self, text: str, title: str = "") -> Dict:
        """Extract prices with contextual analysis"""
        combined_text = f"{title} {text}"
        
        # Extract price ranges
        price_ranges = self.extract_price_ranges(combined_text)
        
        # Extract single prices
        single_prices = self.extract_single_prices(combined_text)
        
        # Analyze context
        context_analysis = self.analyze_price_context(combined_text)
        
        # Combine all prices
        all_prices = []
        
        # Add range prices (use average of range)
        for min_price, max_price in price_ranges:
            all_prices.extend([min_price, max_price])
        
        # Add single prices
        all_prices.extend(single_prices)
        
        # Remove duplicates and sort
        all_prices = sorted(list(set(all_prices)))
        
        result = {
            'extracted_prices': all_prices,
            'price_ranges': price_ranges,
            'single_prices': single_prices,
            'context_analysis': context_analysis,
            'best_price_estimate': None,
            'confidence_score': 0
        }
        
        # Determine best price estimate
        if price_ranges:
            # If we have ranges, use the average of the most reasonable range
            best_range = price_ranges[0]  # Take first range found
            result['best_price_estimate'] = (best_range[0] + best_range[1]) / 2
            result['confidence_score'] = min(0.9, context_analysis['relevance_score'] + 0.3)
        elif single_prices:
            # Use median of single prices
            result['best_price_estimate'] = statistics.median(single_prices)
            result['confidence_score'] = min(0.8, context_analysis['relevance_score'] + 0.2)
        
        return result

# Enhanced version of your original method
def enhanced_extract_price_from_text(self, text: str, title: str = "") -> Optional[Dict]:
    """Enhanced price extraction method for your RateLimitedSERPScraper class"""
    extractor = EnhancedPriceExtractor()
    result = extractor.extract_prices_with_context(text, title)
    
    if result['best_price_estimate']:
        return {
            'price': result['best_price_estimate'],
            'confidence': result['confidence_score'],
            'all_prices': result['extracted_prices'],
            'price_ranges': result['price_ranges'],
            'method': 'enhanced_nltk_extraction'
        }
    
    return None

