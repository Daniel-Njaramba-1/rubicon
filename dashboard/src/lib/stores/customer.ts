import { writable } from "svelte/store";
import { authHelpers } from "./auth";

// =============================================================================
// INTERFACES
// =============================================================================

export interface DashboardCustomerRow {
    customer_id: number;
    username: string;
    email: string;
    firstname: string;
    lastname: string;
    phone: string;
    is_active: boolean;
    email_verified_at: string;
    join_date: string;
    total_orders: number;
    total_spent: number;
    reviews_written: number;
    wishlist_items: number;
}

export interface DashboardCustomerPage {
    rows: DashboardCustomerRow[];
    page: number;
    per_page: number;
    total: number;
    total_pages: number;
    has_next: boolean;
    has_prev: boolean;
}

export interface CustomerPageResponse {
    success: boolean;
    data?: DashboardCustomerPage;
    error?: string;
}

export interface CustomerFilters {
    search?: string;
    sort_by?: 'total_spent' | 'total_orders' | 'join_date' | 'recent';
    active?: boolean;
    per_page?: number;
}

export interface CustomerDetail {
    id: number;
    username: string;
    email: string;
    is_active: boolean;
    email_verified_at: string;
    created_at: string;
    updated_at: string;
    firstname: string;
    lastname: string;
    phone: string;
    address: string;
    
    // Purchase behavior
    total_orders: number;
    total_spent: number;
    average_order_value: number;
    days_since_last_purchase: number;
    
    // Engagement metrics
    reviews_written: number;
    
    // Detailed data arrays
    purchase_frequency: PurchaseFrequency[];
    page_views: PageView[];
    search_queries: SearchQuery[];
    wishlist_items: WishlistItem[];
    interest_rankings: InterestRanking[];
    
    // Discount analytics
    discounts_offered: number;
    discounts_used: number;
}

export interface CustomerDetailResponse {
    success: boolean;
    data?: CustomerDetail;
    error?: string;
}

export interface PurchaseFrequency {
    product_id: number;
    purchase_count: number;
    first_purchase_at: string;
    last_purchase_at: string;
    average_days_between_purchases: number;
    frequency_score: number;
    frequency_rank: number;
    frequency_rank_percentile: number;
    updated_at: string;
}

export interface PageView {
    product_id: number;
    product_name: string;
    view_count: number;
    total_time_spent: number;
    avg_time_per_view: number;
    images_viewed_count: number;
    time_spent_on_reviews: number;
    time_spent_on_images: number;
    bounce_rate: number;
    last_viewed_at: string;
}

export interface SearchQuery {
    query: string;
    search_count: number;
    clicks_count: number;
    click_through_rate: number;
    most_clicked_product: string;
    last_search_date: string;
}

export interface WishlistItem {
    product_id: number;
    product_name: string;
    added_at: string;
    days_in_wishlist: number;
    views_since_added: number;
    has_purchased: boolean;
}

export interface InterestRanking {
    id: number;
    customer_id: number;
    product_id: number;
    wishlist_duration_days: number;
    wishlist_views: number;
    wishlist_score: number;
    wishlist_rank: number;
    search_frequency: number;
    search_recency: number;
    search_score: number;
    search_rank: number;
    total_time_spent: number;
    page_view_count: number;
    time_score: number;
    time_rank: number;
    composite_interest_score: number;
    interest_percentile: number;
    discount_tier: 'high' | 'medium' | 'low' | 'none';
    last_calculated: string;
}

export interface CustomerAnalyticsResponse {
    success: boolean;
    message: string;
    error?: string;
}

// =============================================================================
// STORE STATE
// =============================================================================

interface CustomerState {
    customers: DashboardCustomerRow[];
    currentCustomer: CustomerDetail | null;
    currentPage: DashboardCustomerPage | null;
    isLoading: boolean;
    error: string | null;
    filters: CustomerFilters;
}

const initialState: CustomerState = {
    customers: [],
    currentCustomer: null,
    currentPage: null,
    isLoading: false,
    error: null,
    filters: {
        search: '',
        sort_by: 'recent',
        active: undefined,
        per_page: 12
    }
};

export const customerStore = writable<CustomerState>(initialState);

// =============================================================================
// STORE FUNCTIONS
// =============================================================================

export const customerHelpers = {
    // Get paginated customers with filters
    getAllCustomers: async (pageId: number, filters: CustomerFilters = {}): Promise<CustomerPageResponse> => {
        try {
            customerStore.update(state => ({ ...state, isLoading: true, error: null }));
            
            const authHeader = authHelpers.getAuthHeader();
            if (!authHeader.Authorization) {
                throw new Error("Authentication required");
            }

            // Build query parameters
            const params = new URLSearchParams();
            if (filters.search) params.append('search', filters.search);
            if (filters.sort_by) params.append('sort_by', filters.sort_by);
            if (filters.active !== undefined) params.append('active', filters.active.toString());
            if (filters.per_page) params.append('per_page', filters.per_page.toString());

            const queryString = params.toString();
            const url = `http://localhost:8080/api/admin/customers/page/${pageId}${queryString ? `?${queryString}` : ''}`;

            const response = await fetch(url, {
                method: 'GET',
                headers: {
                    ...authHeader,
                    'Content-Type': 'application/json'
                }
            });

            if (!response.ok) {
                const errorData = await response.json();
                throw new Error(errorData.message || 'Failed to fetch customers');
            }

            const data: DashboardCustomerPage = await response.json();
            
            customerStore.update(state => ({
                ...state,
                customers: data.rows,
                currentPage: data,
                filters: { ...state.filters, ...filters },
                isLoading: false
            }));

            return { success: true, data };

        } catch (error) {
            const errorMessage = error instanceof Error ? error.message : 'An unknown error occurred';
            customerStore.update(state => ({
                ...state,
                error: errorMessage,
                isLoading: false
            }));
            return { success: false, error: errorMessage };
        }
    },

    // Get customer by ID with detailed analytics
    getCustomerById: async (id: number): Promise<CustomerDetailResponse> => {
        try {
            customerStore.update(state => ({ ...state, isLoading: true, error: null }));
            
            const authHeader = authHelpers.getAuthHeader();
            if (!authHeader.Authorization) {
                throw new Error("Authentication required");
            }

            const response = await fetch(`http://localhost:8080/api/admin/customers/${id}`, {
                method: 'GET',
                headers: {
                    ...authHeader,
                    'Content-Type': 'application/json'
                }
            });

            if (!response.ok) {
                const errorData = await response.json();
                throw new Error(errorData.message || 'Failed to fetch customer details');
            }

            const data: CustomerDetail = await response.json();
            
            customerStore.update(state => ({
                ...state,
                currentCustomer: data,
                isLoading: false
            }));

            return { success: true, data };

        } catch (error) {
            const errorMessage = error instanceof Error ? error.message : 'An unknown error occurred';
            customerStore.update(state => ({
                ...state,
                error: errorMessage,
                isLoading: false
            }));
            return { success: false, error: errorMessage };
        }
    },

    // Update customer purchase frequencies
    updatePurchaseFrequencies: async (): Promise<CustomerAnalyticsResponse> => {
        try {
            customerStore.update(state => ({ ...state, isLoading: true, error: null }));
            
            const authHeader = authHelpers.getAuthHeader();
            if (!authHeader.Authorization) {
                throw new Error("Authentication required");
            }

            const response = await fetch('http://localhost:8080/api/admin/customers/update/purchase-frequency', {
                method: 'POST',
                headers: {
                    ...authHeader,
                    'Content-Type': 'application/json'
                }
            });

            if (!response.ok) {
                const errorData = await response.json();
                throw new Error(errorData.message || 'Failed to update purchase frequencies');
            }

            const data = await response.json();
            
            customerStore.update(state => ({ ...state, isLoading: false }));

            return { success: true, message: data.message };

        } catch (error) {
            const errorMessage = error instanceof Error ? error.message : 'An unknown error occurred';
            customerStore.update(state => ({
                ...state,
                error: errorMessage,
                isLoading: false
            }));
            return { success: false, message: errorMessage, error: errorMessage };
        }
    },

    // Compute frequency scores and ranks
    computeFrequencyScoresAndRanks: async (): Promise<CustomerAnalyticsResponse> => {
        try {
            customerStore.update(state => ({ ...state, isLoading: true, error: null }));
            
            const authHeader = authHelpers.getAuthHeader();
            if (!authHeader.Authorization) {
                throw new Error("Authentication required");
            }

            const response = await fetch('http://localhost:8080/api/admin/customers/compute/frequency-ranks', {
                method: 'POST',
                headers: {
                    ...authHeader,
                    'Content-Type': 'application/json'
                }
            });

            if (!response.ok) {
                const errorData = await response.json();
                throw new Error(errorData.message || 'Failed to compute frequency scores and ranks');
            }

            const data = await response.json();
            
            customerStore.update(state => ({ ...state, isLoading: false }));

            return { success: true, message: data.message };

        } catch (error) {
            const errorMessage = error instanceof Error ? error.message : 'An unknown error occurred';
            customerStore.update(state => ({
                ...state,
                error: errorMessage,
                isLoading: false
            }));
            return { success: false, message: errorMessage, error: errorMessage };
        }
    },

    // Compute customer rankings
    computeCustomerRankings: async (): Promise<CustomerAnalyticsResponse> => {
        try {
            customerStore.update(state => ({ ...state, isLoading: true, error: null }));
            
            const authHeader = authHelpers.getAuthHeader();
            if (!authHeader.Authorization) {
                throw new Error("Authentication required");
            }

            const response = await fetch('http://localhost:8080/api/admin/customers/compute/customer-ranks', {
                method: 'POST',
                headers: {
                    ...authHeader,
                    'Content-Type': 'application/json'
                }
            });

            if (!response.ok) {
                const errorData = await response.json();
                throw new Error(errorData.message || 'Failed to compute customer rankings');
            }

            const data = await response.json();
            
            customerStore.update(state => ({ ...state, isLoading: false }));

            return { success: true, message: data.message };

        } catch (error) {
            const errorMessage = error instanceof Error ? error.message : 'An unknown error occurred';
            customerStore.update(state => ({
                ...state,
                error: errorMessage,
                isLoading: false
            }));
            return { success: false, message: errorMessage, error: errorMessage };
        }
    },

    // Update filters
    updateFilters: (filters: Partial<CustomerFilters>) => {
        customerStore.update(state => ({
            ...state,
            filters: { ...state.filters, ...filters }
        }));
    },

    // Clear current customer
    clearCurrentCustomer: () => {
        customerStore.update(state => ({
            ...state,
            currentCustomer: null
        }));
    },

    // Clear error
    clearError: () => {
        customerStore.update(state => ({
            ...state,
            error: null
        }));
    },

    // Reset store to initial state
    reset: () => {
        customerStore.set(initialState);
    }
};

// =============================================================================
// DERIVED STORES
// =============================================================================

export const customers = {
    subscribe: customerStore.subscribe
};

export const currentCustomer = {
    subscribe: customerStore.subscribe
};

export const customerFilters = {
    subscribe: customerStore.subscribe
};

export const customerLoading = {
    subscribe: customerStore.subscribe
};

export const customerError = {
    subscribe: customerStore.subscribe
};
