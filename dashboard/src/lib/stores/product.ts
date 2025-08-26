import { writable } from "svelte/store";
import { authHelpers } from "./auth";

export interface ProductCard {
    product_id: number;
    product_name: string;
    category_name: string;
    brand_name: string;
    image_url: string;
    base_price: number;
    quantity: number;
    is_available: boolean;
    average_rating: number;
}

export interface PaginatedProductCards {
    cards: ProductCard[];
    page_id: number;
    per_page: number;
    total: number;
    total_pages: number;
    has_next: boolean;
    has_prev: boolean;
}

export interface ProductCardResponse {
    success: boolean;
    data?: PaginatedProductCards;
    error?: string;
}

export interface ProductFilters {
    category?: string;
    brand?: string;
    search?: string;
}

export interface ProductDetail {
    id: number;
    brand_id: number;
    brand_name: string;
    category_id: number;
    category_name: string;
    name: string;
    description: string;
    is_available: boolean;
    created_at: string;
    updated_at: string;
    image_url: string; 
    base_price: number;
    recommended_price: number;
    min_price: number;
    max_price: number;
    quantity: number;
    last_restocked_at: string;
    average_rating: number;
    review_count: number;
    total_sales_count: number;
    total_revenue: number;
    sales_velocity_30d: number;
    category_rank: number;
}

export interface ProductDetailResponse {
    success: boolean;
    data?: ProductDetail;
    error?: string;
}

export interface CreateProductRequest {
    category_id: number;
    brand_id: number;
    name: string;
    description: string;
    image: File; 
    quantity: number;
}

export interface UpdateProductRequest {
    id: number;
    name: string;
    description: string;
    category_id: number;
    brand_id: number;
}

export interface UpdatePricingRequest {
    product_id: number;
    base_price: number;
    recommended_price: number;
    min_price: number;
    max_price: number;
}

export interface SERPResult {
    id: number;
    product_id: number;
    price_recommendation_id: number;
    title?: string | null;
    snippet?: string | null;
    link?: string | null;
    source?: string | null;
    extracted_price?: number | null;
    search_query?: string | null;
    scraped_at: string;
}

export interface PriceRecommendation {
    id: number;
    product_id: number;
    median_price?: number | null;
    min_price?: number | null;
    max_price?: number | null;
    created_at: string;
    serp_results?: SERPResult[];
}

export interface PriceRecommendationResponse {
    success: boolean;
    data?: PriceRecommendation[];
    error?: string;
}

export interface Review {
    id: number;
    customer_id: number;
    customer_username: string;
    product_id: number;
    rating: number;
    comment?: string;
    created_at: string;
    updated_at: string;
}

export interface Sale {
    id: number;
    customer_id: number;
    customer_username: string;
    product_id: number;
    sale_price: number;
    quantity: number;
    discount_data: JSON;
    created_at: string;
    updated_at: string;
}

export const productCards = writable<ProductCard[]>([]);
export const selectedProduct = writable<ProductDetail | null>(null);
export const priceRecommendations = writable<PriceRecommendation[]>([]);
export const isLoading = writable<boolean>(false);
export const error = writable<string | null>(null);

const API_BASE_URL = "http://localhost:8080/api/admin";
const CRAWL_API = "http://localhost:5872";

export const productHelpers = {
    fetchProductCards: async (page: number = 1, filters: ProductFilters = {}): Promise<ProductCardResponse> => {
        isLoading.set(true);
        error.set(null);

        try {

            const params = new URLSearchParams();
            if (filters.category) params.append('category', filters.category);
            if (filters.brand) params.append('brand', filters.brand);
            if (filters.search) params.append('search', filters.search);

            const queryString = params.toString();
            const url = `${API_BASE_URL}/products/page/${page}${queryString ? `?${queryString}` : ''}`;

            const response = await fetch(url, {
                method: "GET",
                headers: {
                    "Content-Type": "application/json",
                    ...authHelpers.getAuthHeader()
                },
            });

            if (!response.ok) {
                const errorData = await response.json();
                const errorMessage = errorData.message || "Failed to fetch products";
                error.set(errorMessage);
                return { success: false, error: errorMessage };
            }

            const data: PaginatedProductCards = await response.json();
            productCards.set(data.cards);
            return { success: true, data };

        } catch (err) {
            const errorMessage = err instanceof Error ? err.message : "Network error occurred";
            error.set(errorMessage);
            return { success: false, error: errorMessage };
        } finally {
            isLoading.set(false);
        }
    },

    getProductDetails: async (productId: number): Promise<ProductDetailResponse> => {
        isLoading.set(true);
        error.set(null);

        try {
            const response = await fetch(`${API_BASE_URL}/products/${productId}`, {
                method: "GET",
                headers: {
                    "Content-Type": "application/json",
                    ...authHelpers.getAuthHeader()
                },
            });

            if (!response.ok) {
                const errorData = await response.json();
                const errorMessage = errorData.message || "Failed to fetch product details";
                error.set(errorMessage);
                return { success: false, error: errorMessage };
            }

            const data: ProductDetail = await response.json();
            selectedProduct.set(data);
            return { success: true, data };

        } catch (err) {
            const errorMessage = err instanceof Error ? err.message : "Network error occurred";
            error.set(errorMessage);
            return { success: false, error: errorMessage };
        } finally {
            isLoading.set(false);
        }
    },

    createProduct: async (productData: CreateProductRequest): Promise<{ success: boolean; error?: string }> => {
        isLoading.set(true);
        error.set(null);

        try {
            const formData = new FormData();
            formData.append('category_id', productData.category_id.toString());
            formData.append('brand_id', productData.brand_id.toString());
            formData.append('name', productData.name);
            formData.append('description', productData.description);
            formData.append('quantity', productData.quantity.toString());
            formData.append('image', productData.image);
            
            const response = await fetch(`${API_BASE_URL}/products`, {
                method: "POST",
                headers: {
                    ...authHelpers.getAuthHeader()
                },
                body: formData
            });

            if (!response.ok) {
                const errorData = await response.json();
                const errorMessage = errorData.message || "Failed to create product";
                error.set(errorMessage);
                return { success: false, error: errorMessage };
            }

            // Refresh product cards after successful creation
            await productHelpers.fetchProductCards();
            return { success: true };

        } catch (err) {
            const errorMessage = err instanceof Error ? err.message : "Network error occurred";
            error.set(errorMessage);
            return { success: false, error: errorMessage };
        } finally {
            isLoading.set(false);
        }
    },

    updateProductDetails: async (productId: number, updates: UpdateProductRequest): Promise<{ success: boolean; error?: string }> => {
        isLoading.set(true);
        error.set(null);

        try {
            const response = await fetch(`${API_BASE_URL}/products/${productId}`, {
                method: "PUT",
                headers: {
                    "Content-Type": "application/json",
                    ...authHelpers.getAuthHeader()
                },
                body: JSON.stringify(updates)
            });

            if (!response.ok) {
                const errorData = await response.json();
                const errorMessage = errorData.message || "Failed to update product";
                error.set(errorMessage);
                return { success: false, error: errorMessage };
            }

            // Refresh product details after successful update
            await productHelpers.getProductDetails(productId);
            return { success: true };

        } catch (err) {
            const errorMessage = err instanceof Error ? err.message : "Network error occurred";
            error.set(errorMessage);
            return { success: false, error: errorMessage };
        } finally {
            isLoading.set(false);
        }
    },

    updateProductImage: async (productId: number, image: File): Promise<{ success: boolean; error?: string }> => {
        isLoading.set(true);
        error.set(null);

        try {
            const formData = new FormData();
            formData.append('image', image);
            
            
            const response = await fetch(`${API_BASE_URL}/products/${productId}/image`, {
                method: "PUT",
                headers: {
                    ...authHelpers.getAuthHeader()
                },
                body: formData
            });

            if (!response.ok) {
                const errorData = await response.json();
                const errorMessage = errorData.message || "Failed to update product image";
                error.set(errorMessage);
                return { success: false, error: errorMessage };
            }

            // Refresh product details after successful update
            await productHelpers.getProductDetails(productId);
            return { success: true };

        } catch (err) {
            const errorMessage = err instanceof Error ? err.message : "Network error occurred";
            error.set(errorMessage);
            return { success: false, error: errorMessage };
        } finally {
            isLoading.set(false);
        }
    },

    updateProductPricing: async (productId: number, pricing: UpdatePricingRequest): Promise<{ success: boolean; error?: string }> => {
        isLoading.set(true);
        error.set(null);

        try {
            const response = await fetch(`${API_BASE_URL}/products/${productId}/pricing`, {
                method: "PUT",
                headers: {
                    "Content-Type": "application/json",
                    ...authHelpers.getAuthHeader()
                },
                body: JSON.stringify(pricing)
            });

            if (!response.ok) {
                const errorData = await response.json();
                const errorMessage = errorData.message || "Failed to update product pricing";
                error.set(errorMessage);
                return { success: false, error: errorMessage };
            }

            // Refresh product details after successful update
            await productHelpers.getProductDetails(productId);
            return { success: true };

        } catch (err) {
            const errorMessage = err instanceof Error ? err.message : "Network error occurred";
            error.set(errorMessage);
            return { success: false, error: errorMessage };
        } finally {
            isLoading.set(false);
        }
    },

    restock: async (productId: number, quantity: number): Promise<{ success: boolean; error?: string }> => {
        isLoading.set(true);
        error.set(null);

        try {
            const response = await fetch(`${API_BASE_URL}/products/${productId}/restock`, {
                method: "POST",
                headers: {
                    "Content-Type": "application/json",
                    ...authHelpers.getAuthHeader()
                },
                body: JSON.stringify({ quantity })
            });

            if (!response.ok) {
                const errorData = await response.json();
                const errorMessage = errorData.message || "Failed to restock product";
                error.set(errorMessage);
                return { success: false, error: errorMessage };
            }

            // Refresh product details after successful restock
            await productHelpers.getProductDetails(productId);
            return { success: true };

        } catch (err) {
            const errorMessage = err instanceof Error ? err.message : "Network error occurred";
            error.set(errorMessage);
            return { success: false, error: errorMessage };
        } finally {
            isLoading.set(false);
        }
    }, 

    scrapeSERP: async (productId: number): Promise<{ success: boolean; error?: string }> => {
        isLoading.set(true);
        error.set(null);

        try {
            const response = await fetch(`${CRAWL_API}/crawl/${productId}`, {
                method: "POST",
                headers: {
                    "Content-Type": "application/json",
                },
                body: JSON.stringify({
                    max_results: 10  // Optional: specify max results
                })
            });

            if (!response.ok) {
                const errorData = await response.json();
                const errorMessage = errorData.error || "Failed to scrape SERP data";
                error.set(errorMessage);
                return { success: false, error: errorMessage };
            }

            const data = await response.json();
            
            if (!data.success) {
                const errorMessage = data.error || "SERP scraping failed";
                error.set(errorMessage);
                return { success: false, error: errorMessage };
            }

            console.log(`SERP scraping completed for product ${productId}:`, {
                total_results: data.total_results,
                price_analysis: data.price_analysis
            });

            return { success: true };

        } catch (err) {
            const errorMessage = err instanceof Error ? err.message : "Network error occurred";
            error.set(errorMessage);
            return { success: false, error: errorMessage };
        } finally {
            isLoading.set(false);
        }
    },

    getPriceRecommendations: async (productId: number): Promise<PriceRecommendationResponse> => {
        isLoading.set(true);
            error.set(null);

            try {
                const response = await fetch(`${API_BASE_URL}/products/${productId}/price-recommendations`, {
                    method: "GET",
                    headers: {
                        "Content-Type": "application/json",
                        ...authHelpers.getAuthHeader()
                    },
                });

                if (!response.ok) {
                    const errorMessage = "Failed to get price recommendation";
                    error.set(errorMessage);
                    return { success: false, error: errorMessage };
                }

                const data: PriceRecommendation[] = await response.json();
                priceRecommendations.set(data);
                return { 
                    success: true, 
                    data
                };

            } catch (err) {
                const errorMessage = err instanceof Error ? err.message : "Network error occurred";
                error.set(errorMessage);
                return { success: false, error: errorMessage };
            } finally {
                isLoading.set(false);
            }
    },

    markProductAvailable: async (productId: number): Promise<{ success: boolean; error?: string }> => {
        isLoading.set(true);
        error.set(null);

        try {
            const response = await fetch(`${API_BASE_URL}/products/${productId}/available`, {
                method: "PATCH",
                headers: {
                    "Content-Type": "application/json",
                    ...authHelpers.getAuthHeader()
                }
            });

            if (!response.ok) {
                const errorData = await response.json();
                const errorMessage = errorData.message || "Failed to mark product as available";
                error.set(errorMessage);
                return { success: false, error: errorMessage };
            }

            // Refresh product details after successful update
            await productHelpers.getProductDetails(productId);
            return { success: true };

        } catch (err) {
            const errorMessage = err instanceof Error ? err.message : "Network error occurred";
            error.set(errorMessage);
            return { success: false, error: errorMessage };
        } finally {
            isLoading.set(false);
        }
    },

    getProductReviews: async (productId: number): Promise<{ success: boolean; error?: string }> => {
        // TODO: Implement product reviews functionality
        return { success: false, error: "Not implemented yet" };
    },

    getProductSales: async (productId: number): Promise<{ success: boolean; error?: string }> => {
        // TODO: Implement product sales functionality
        return { success: false, error: "Not implemented yet" };
    },

    updateProductMetrics: async (productId: number): Promise<{ success: boolean; error?: string }> => {
        // TODO: Implement product metrics update functionality
        return { success: false, error: "Not implemented yet" };
    },

    // Helper function to clear stores
    clearError: () => {
        error.set(null);
    },

    clearSelectedProduct: () => {
        selectedProduct.set(null);
    }

};