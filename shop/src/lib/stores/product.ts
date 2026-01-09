import { writable } from "svelte/store";
import { authHelpers } from "./auth";

// Updated interfaces to match Go backend models
export interface ShopProductCard {
    product_id: number;
    product_name: string;
    category_name: string;
    brand_name: string;
    image_url: string | null;
    base_price: number | null;
    quantity: number | null;
    is_available: boolean;
    average_rating: number | null;
    has_discount: boolean;
    discount_type: string | null;
    discount_percentage: number | null;
    discounted_price: number | null;
    expires_at: string | null;
    in_bundle: boolean;
    bundle_id: number | null;
    bundle_discount: number | null;
    discount_priority: number | null;
    bundle_priority: number | null;
    sales_velocity: number | null;
    created_at: string;
}

export interface BundleProduct {
    product_id: number;
    product_name: string;
    image_url: string | null;
    base_price: number | null;
}

interface ShopProductBundle {
    bundle_id: number;
    products: BundleProduct[];
    discount_percentage: number;
    original_total: number;
    discount_amount: number;
    final_total: number;
    is_active: boolean;
    expires_at?: string;
    created_at: string;
}

export interface ShopProductPage {
    cards: ShopProductCard[];
    page: number;
    per_page: number;
    total: number;
    total_pages: number;
    has_next: boolean;
    has_prev: boolean;
    search_id?: number;
}

export interface Review {
    id: number;
    customer_id: number;
    product_id: number;
    rating: number;
    comment: string | null;
    created_at: string;
    updated_at: string;
}

export interface ShopProductDetails {
    id: number;
    category_id: number;
    category_name: string;
    brand_id: number;
    brand_name: string;
    name: string;
    description: string | null;
    is_available: boolean;
    attributes: any; // JSONB type
    created_at: string;
    updated_at: string;
    image_url: string | null;
    base_price: number | null;
    in_stock: boolean;
    average_rating: number | null;
    review_count: number | null;
    has_discount: boolean;
    discount_type: string;
    discount_percentage: number | null;
    discounted_price: number | null;
    discount_reason: string | null;
    discount_expires_at: string | null;
    available_bundles: ShopProductBundle[];
    reviews: Review[];
    search_id?: number;
}

export interface CustomerSearchQuery {
    id: number;
    customer_id: number;
    query: string;
    created_at: string;
}

export interface ProductFilters {
    category?: string;
    brand?: string;
    search?: string;
    discounted?: boolean;
    in_bundle?: boolean;
}

// Store state
export const productPage = writable<ShopProductPage | null>(null);
// export const bundles = writable<ShopProductBundle[] | null>(null);
export const productDetails = writable<ShopProductDetails | null>(null);
export const wishlist = writable<ShopProductPage | null>(null);
export const searchHistory = writable<CustomerSearchQuery[]>([]);
export const isLoading = writable<boolean>(false);
export const error = writable<string | null>(null);

const API_BASE_URL = "http://localhost:8080/api/customer";

export const productHelpers = {
    // Fetch paginated product cards with filters
    fetchProductCards: async (
        page: number = 1, 
        perPage: number = 12, 
        filters: ProductFilters = {}
    ): Promise<{success: boolean; data?: ShopProductPage; error?: string}> => {
        isLoading.set(true);
        error.set(null);

        try {
            const queryParams = new URLSearchParams();
            if (perPage !== 12) queryParams.append('per_page', perPage.toString());
            if (filters.category) queryParams.append('category', filters.category);
            if (filters.brand) queryParams.append('brand', filters.brand);
            if (filters.search) queryParams.append('search', filters.search);
            if (filters.discounted) queryParams.append('discounted', 'true');
            if (filters.in_bundle) queryParams.append('in_bundle', 'true');

            const url = `${API_BASE_URL}/products/page/${page}${queryParams.toString() ? '?' + queryParams.toString() : ''}`;
            
            const response = await fetch(url, {
                method: "GET",
                headers: {
                    "Content-Type": "application/json",
                    ...authHelpers.getAuthHeader()
                },
            });

            if (!response.ok) {
                const errorData = await response.json();
                const errorMessage = errorData.error || "Failed to fetch products";
                error.set(errorMessage);
                return { success: false, error: errorMessage };
            }

            const data: ShopProductPage = await response.json();
            productPage.set(data);
            return { success: true, data };
        } catch (err) {
            const errorMessage = "Failed to fetch products";
            error.set(errorMessage);
            return { success: false, error: errorMessage };
        } finally {
            isLoading.set(false);
        }
    },

    fetchBundles: async (): Promise<{success: boolean; data?: ShopProductBundle[]; error?: string}> => {
        isLoading.set(true);
        error.set(null);

        try {
            const url = `${API_BASE_URL}/bundles`;
            
            const response = await fetch(url, {
                method: "GET",
                headers: {
                    "Content-Type": "application/json",
                    ...authHelpers.getAuthHeader()
                },
            });

            if (!response.ok) {
                const errorData = await response.json();
                const errorMessage = errorData.error || "Failed to fetch product bundles";
                error.set(errorMessage);
                return { success: false, error: errorMessage };
            }

            const data: ShopProductBundle[] = await response.json();
            return { success: true, data };
        } catch (err) {
            const errorMessage = "Failed to fetch product bundles";
            error.set(errorMessage);
            return { success: false, error: errorMessage };
        } finally {
            isLoading.set(false);
        }
    },

    // Get detailed product information
    getProductDetails: async (
        productId: number, 
        searchId?: number
    ): Promise<{success: boolean; data?: ShopProductDetails; error?: string}> => {
        isLoading.set(true);
        error.set(null);

        try {
            const queryParams = new URLSearchParams();
            if (searchId) queryParams.append('search_id', searchId.toString());
            
            const url = `${API_BASE_URL}/products/${productId}${queryParams.toString() ? '?' + queryParams.toString() : ''}`;
            
            const response = await fetch(url, {
                method: "GET",
                headers: {
                    "Content-Type": "application/json",
                    ...authHelpers.getAuthHeader()
                },
            });

            if (!response.ok) {
                const errorData = await response.json();
                const errorMessage = errorData.error || "Failed to fetch product details";
                error.set(errorMessage);
                return { success: false, error: errorMessage };
            }

            const data: ShopProductDetails = await response.json();
            productDetails.set(data);
            return { success: true, data };
        } catch (err) {
            const errorMessage = "Failed to fetch product details";
            error.set(errorMessage);
            return { success: false, error: errorMessage };
        } finally {
            isLoading.set(false);
        }
    },

    // Add product to wishlist
    addToWishlist: async (productId: number): Promise<{success: boolean; message?: string; error?: string}> => {
        error.set(null);
        
        try {
            const response = await fetch(`${API_BASE_URL}/products/${productId}/wishlist`, {
                method: "POST",
                headers: {
                    "Content-Type": "application/json",
                    ...authHelpers.getAuthHeader()
                },
            });

            const data = await response.json();
            
            if (!response.ok) {
                const errorMessage = data.error || "Failed to add to wishlist";
                error.set(errorMessage);
                return { success: false, error: errorMessage };
            }

            return { success: true, message: data.message };
        } catch (err) {
            const errorMessage = "Failed to add to wishlist";
            error.set(errorMessage);
            return { success: false, error: errorMessage };
        }
    },

    // Remove product from wishlist
    removeFromWishlist: async (productId: number): Promise<{success: boolean; message?: string; error?: string}> => {
        error.set(null);
        
        try {
            const response = await fetch(`${API_BASE_URL}/products/${productId}/wishlist`, {
                method: "DELETE",
                headers: {
                    "Content-Type": "application/json",
                    ...authHelpers.getAuthHeader()
                }
            });

            const data = await response.json();
            
            if (!response.ok) {
                const errorMessage = data.error || "Failed to remove from wishlist";
                error.set(errorMessage);
                return { success: false, error: errorMessage };
            }

            return { success: true, message: data.message };
        } catch (err) {
            const errorMessage = "Failed to remove from wishlist";
            error.set(errorMessage);
            return { success: false, error: errorMessage };
        }
    },

    // Fetch customer wishlist
    fetchWishlist: async (
        page: number = 1, 
        perPage: number = 12
    ): Promise<{success: boolean; data?: ShopProductPage; error?: string}> => {
        isLoading.set(true);
        error.set(null);
        
        try {
            const queryParams = new URLSearchParams();
            if (page !== 1) queryParams.append('page', page.toString());
            if (perPage !== 12) queryParams.append('per_page', perPage.toString());
            
            const url = `${API_BASE_URL}/wishlist${queryParams.toString() ? '?' + queryParams.toString() : ''}`;
            
            const response = await fetch(url, {
                method: "GET",
                headers: {
                    "Content-Type": "application/json",
                    ...authHelpers.getAuthHeader()
                }
            });

            if (!response.ok) {
                const errorData = await response.json();
                const errorMessage = errorData.error || "Failed to fetch wishlist";
                error.set(errorMessage);
                return { success: false, error: errorMessage };
            }

            const data: ShopProductPage = await response.json();
            wishlist.set(data);
            return { success: true, data };
        } catch (err) {
            const errorMessage = "Failed to fetch wishlist";
            error.set(errorMessage);
            return { success: false, error: errorMessage };
        } finally {
            isLoading.set(false);
        }
    },

    // Submit product review
    reviewProduct: async (
        productId: number, 
        rating: number, 
        comment?: string
    ): Promise<{success: boolean; message?: string; error?: string}> => {
        error.set(null);
        
        try {
            const response = await fetch(`${API_BASE_URL}/products/${productId}/review`, {
                method: "POST",
                headers: {
                    "Content-Type": "application/json",
                    ...authHelpers.getAuthHeader()
                },
                body: JSON.stringify({
                    rating,
                    comment: comment || null
                })
            });

            const data = await response.json();
            
            if (!response.ok) {
                const errorMessage = data.error || "Failed to submit review";
                error.set(errorMessage);
                return { success: false, error: errorMessage };
            }

            return { success: true, message: data.message };
        } catch (err) {
            const errorMessage = "Failed to submit review";
            error.set(errorMessage);
            return { success: false, error: errorMessage };
        }
    },

    // Record search query (for analytics)
    recordSearchQuery: async (query: string): Promise<{success: boolean; search_id?: number; error?: string}> => {
        error.set(null);
        
        try {
            const response = await fetch(`${API_BASE_URL}/products/record/query?query=${encodeURIComponent(query)}`, {
                method: "POST",
                headers: {
                    "Content-Type": "application/json",
                    ...authHelpers.getAuthHeader()
                }
            });

            const data = await response.json();
            
            if (!response.ok) {
                const errorMessage = data.error || "Failed to record search query";
                error.set(errorMessage);
                return { success: false, error: errorMessage };
            }

            return { success: true, search_id: data.search_id };
        } catch (err) {
            const errorMessage = "Failed to record search query";
            error.set(errorMessage);
            return { success: false, error: errorMessage };
        }
    },

    // Record search click (for analytics)
    recordSearchClick: async (
        searchId: number, 
        productId: number
    ): Promise<{success: boolean; message?: string; error?: string}> => {
        error.set(null);
        
        try {
            const response = await fetch(`${API_BASE_URL}/search/${searchId}/click/${productId}`, {
                method: "POST",
                headers: {
                    "Content-Type": "application/json",
                    ...authHelpers.getAuthHeader()
                }
            });

            const data = await response.json();
            
            if (!response.ok) {
                const errorMessage = data.error || "Failed to record search click";
                error.set(errorMessage);
                return { success: false, error: errorMessage };
            }

            return { success: true, message: data.message };
        } catch (err) {
            const errorMessage = "Failed to record search click";
            error.set(errorMessage);
            return { success: false, error: errorMessage };
        }
    },

    // Track product page interactions (for analytics)
    trackProductPageInteraction: async (
        productId: number,
        metrics: {
            time_spent_on_reviews?: number;
            time_spent_on_images?: number;
            total_time_spent: number;
            images_viewed_count: number;
        }
    ): Promise<{success: boolean; message?: string; error?: string}> => {
        error.set(null);
        
        try {
            const response = await fetch(`${API_BASE_URL}/products/${productId}/track`, {
                method: "POST",
                headers: {
                    "Content-Type": "application/json",
                    ...authHelpers.getAuthHeader()
                },
                body: JSON.stringify(metrics)
            });

            const data = await response.json();
            
            if (!response.ok) {
                const errorMessage = data.error || "Failed to track interaction";
                error.set(errorMessage);
                return { success: false, error: errorMessage };
            }

            return { success: true, message: data.message };
        } catch (err) {
            const errorMessage = "Failed to track interaction";
            error.set(errorMessage);
            return { success: false, error: errorMessage };
        }
    },

    // Get customer search history
    getSearchHistory: async (limit: number = 10): Promise<{success: boolean; data?: CustomerSearchQuery[]; error?: string}> => {
        error.set(null);
        
        try {
            const response = await fetch(`${API_BASE_URL}/search/history?limit=${limit}`, {
                method: "GET",
                headers: {
                    "Content-Type": "application/json",
                    ...authHelpers.getAuthHeader()
                }
            });

            if (!response.ok) {
                const errorData = await response.json();
                const errorMessage = errorData.error || "Failed to fetch search history";
                error.set(errorMessage);
                return { success: false, error: errorMessage };
            }

            const data: CustomerSearchQuery[] = await response.json();
            searchHistory.set(data);
            return { success: true, data };
        } catch (err) {
            const errorMessage = "Failed to fetch search history";
            error.set(errorMessage);
            return { success: false, error: errorMessage };
        }
    },

    // Utility functions
    createProductSlug: (product: ShopProductCard | ShopProductDetails): string => {
        const productName = 'name' in product ? product.name : product.product_name;
        const productId = 'id' in product ? product.id : product.product_id;
        const nameSlug = productName
            .toLowerCase()
            .replace(/[^\w\s-]/g, '')
            .replace(/\s+/g, '-')
            .replace(/-+/g, '-');
        
        return `${nameSlug}-${productId}`;
    },

    extractIdFromSlug: (slug: string): number | null => {
        const parts = slug.split('-');
        const idString = parts[parts.length - 1];
        
        if (parts.length > 1 && idString) {
            const id = parseInt(idString, 10);
            if (!isNaN(id)) {
                return id;
            }
        }
        
        console.error(`Could not extract valid ID from slug: "${slug}"`);
        return null;
    },

    // Helper to format price with currency
    formatPrice: (price: number | null): string => {
        if (price === null || price === undefined) return 'Price not available';
        return new Intl.NumberFormat('en-US', {
            style: 'currency',
            currency: 'USD'
        }).format(price);
    },

    // Helper to calculate discount percentage
    calculateSavings: (originalPrice: number | null, discountedPrice: number | null): number => {
        if (!originalPrice || !discountedPrice || originalPrice <= discountedPrice) return 0;
        return Math.round(((originalPrice - discountedPrice) / originalPrice) * 100);
    }
};

// Reset functions for store cleanup
export const resetProductStores = () => {
    productPage.set(null);
    productDetails.set(null);
    wishlist.set(null);
    searchHistory.set([]);
    error.set(null);
    isLoading.set(false);
};