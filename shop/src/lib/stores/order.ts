import { writable } from "svelte/store";
import { authHelpers } from "./auth";

export interface Cart {
    customer_id: number;
    items: CartItem[];
    available_bundles?: CartBundle[];
    subtotal_before_discount: number;
    total_discount_amount: number;
    total_amount: number;
    item_count: number;
    has_discounts: boolean;
}

export interface CartItem {
    id: number;
    customer_id: number;
    product_id: number;
    quantity: number;
    is_processed: boolean;
    added_at: string;
    updated_at: string;

    product_name: string;
    product_image?: string | null;
    product_base_price?: number | null;
    product_stock?: number | null;

    has_discount: boolean;
    discount_percentage?: number | null;
    discounted_price?: number | null;
    discount_reason?: string | null;
    discount_expires_at?: string | null;

    item_total: number;
}

export interface CartBundleProduct {
    product_id: number;
    product_name: string;
    image_url?: string | null;
    base_price?: number | null;
    is_in_cart: boolean;
    cart_quantity?: number;
}

export interface CartBundle {
    bundle_id: number;
    product_ids: number[];
    discount_percentage: number;
    discount_type: string;
    original_total: number;
    discounted_total: number;
    savings_amount: number;
    products: CartBundleProduct[];
    is_applicable: boolean;
}

export interface CartResponse {
    success: boolean;
    data?: Cart;
    error?: string;
}

export interface Payment {
    id: number;
    order_id: number;
    payment_method: string;
    amount: number;
    status: string;
    transaction_id?: string | null;
    created_at: string;
    updated_at: string;
}

export interface OrderBundleProducts {
    id: number;
    order_bundle_id: number;
    product_id: number;
    quantity: number;
    unit_price: number;
    line_total: number;
    created_at: string;
}

export interface OrderBundle {
    id: number;
    order_id: number;
    bundle_id: number;
    discount_id: number;
    bundle_original_total: number;
    bundle_discount_amount: number;
    bundle_final_total: number;
    created_at: string;
    products: OrderBundleProducts[];
}

export interface OrderItem {
    id: number;
    order_id: number;
    product_id: number;
    product_name: string;
    product_image?: string | null;
    quantity: number;
    unit_price: number;
    original_unit_price: number;
    discount_id?: number | null;
    discount_amount: number;
    discount_type?: string | null;
    discount_reason?: string | null;
    line_total: number;
    created_at: string;
}

export interface Order {
    id: number;
    customer_id: number;
    customer_email: string;
    customer_name: string;
    customer_address: string;
    status: string;
    subtotal_before_discount: number;
    total_discount_amount: number;
    total_amount: number;
    created_at: string;
    updated_at: string;
    single_items: OrderItem[];
    bundle_items: OrderBundle[];
    payment?: Payment;
    total_items_count: number;
    total_savings: number;
}

export interface OrderResponse {
    success: boolean;
    data?: Order;
    error?: string;
}

export interface Receipt {
    id: number;
    customer_id: number;
    customer_email: string;
    customer_name: string;
    customer_address?: string;
    status: string;
    subtotal_before_discount: number;
    total_discount_amount: number;
    total_amount: number;
    created_at: string;
    updated_at: string;
    total_items_count: number;
    total_savings: number;
}

export interface ReceiptsResponse {
    success: boolean;
    data?: Receipt[];
    error?: string;
}

const API_BASE_URL = "http://localhost:8080/api/customer";

export const cartHelpers = {
    // Get cart with all items and available bundles
    fetchCart: async (): Promise<CartResponse> => {
        try {
            const response = await fetch(`${API_BASE_URL}/cart`, {
                method: "GET",
                headers: {
                    "Content-Type": "application/json",
                    ...authHelpers.getAuthHeader()
                },
            });

            if (!response.ok) {
                const errorData = await response.json();
                const errorMessage = errorData.error || "Failed to fetch cart.";                
                return { success: false, error: errorMessage };
            }

            const data: Cart = await response.json();
            return { success: true, data };
        } catch (err) {
            return { success: false, error: "Failed to fetch cart." };
        }
    },

    // Add individual item to cart
    addItemToCart: async (productId: number, quantity: number = 1): Promise<CartResponse> => {
        try {
            const url = `${API_BASE_URL}/cart/items/${productId}`;
            const response = await fetch(url, {
                method: "POST",
                headers: {
                    "Content-Type": "application/json",
                    ...authHelpers.getAuthHeader()
                },
                body: JSON.stringify({
                    quantity
                })
            });

            if (!response.ok) {
                const errorData = await response.json();
                const errorMessage = errorData.error || "Failed to add item to cart.";                
                return { success: false, error: errorMessage };
            }

            return { success: true };
        } catch (err) {
            return { success: false, error: "Failed to add item to cart" };
        }
    },

    // Add bundle to cart
    addBundleToCart: async (bundleId: number): Promise<CartResponse> => {
        try {
            const response = await fetch(`${API_BASE_URL}/cart/bundles/${bundleId}`, {
                method: "POST",
                headers: {
                    "Content-Type": "application/json",
                    ...authHelpers.getAuthHeader()
                }
            });

            if (!response.ok) {
                const errorData = await response.json();
                const errorMessage = errorData.error || "Failed to add bundle to cart.";                
                return { success: false, error: errorMessage };
            }

            return { success: true };
        } catch (err) {
            return { success: false, error: "Failed to add bundle to cart" };
        }
    },
    
    // Remove individual item from cart using cart item ID
    removeItemFromCart: async (cartItemId: number): Promise<CartResponse> => {
        try {
            const response = await fetch(`${API_BASE_URL}/cart/item/${cartItemId}`, {
                method: "DELETE",
                headers: {
                    "Content-Type": "application/json",
                    ...authHelpers.getAuthHeader()
                }
            });

            if (!response.ok) {
                const errorData = await response.json();
                const errorMessage = errorData.error || "Failed to remove item from cart.";                
                return { success: false, error: errorMessage };
            }

            return { success: true };
        } catch (err) {
            return { success: false, error: "Failed to remove item from cart" };
        }
    },

    // Remove bundle from cart
    removeBundleFromCart: async (bundleId: number): Promise<CartResponse> => {
        try {
            const response = await fetch(`${API_BASE_URL}/cart/bundle/${bundleId}`, {
                method: "DELETE",
                headers: {
                    "Content-Type": "application/json",
                    ...authHelpers.getAuthHeader()
                }
            });

            if (!response.ok) {
                const errorData = await response.json();
                const errorMessage = errorData.error || "Failed to remove bundle from cart.";                
                return { success: false, error: errorMessage };
            }

            return { success: true };
        } catch (err) {
            return { success: false, error: "Failed to remove bundle from cart" };
        }
    },

    // Clear entire cart
    clearCart: async (): Promise<CartResponse> => {
        try {
            const response = await fetch(`${API_BASE_URL}/cart`, {
                method: "DELETE",
                headers: {
                    "Content-Type": "application/json",
                    ...authHelpers.getAuthHeader()
                },
            });

            if (!response.ok) {
                const errorData = await response.json();
                const errorMessage = errorData.error || "Failed to clear cart.";                
                return { success: false, error: errorMessage };
            }

            return { success: true };
        } catch (err) {
            return { success: false, error: "Failed to clear cart" };
        }
    },

    // Generate order from cart
    generateOrder: async (): Promise<CartResponse> => {
        try {
            const response = await fetch(`${API_BASE_URL}/orders`, {
                method: "POST",
                headers: {
                    "Content-Type": "application/json",
                    ...authHelpers.getAuthHeader()
                }
            });

            if (!response.ok) {
                const errorData = await response.json();
                const errorMessage = errorData.error || "Failed to generate order.";                
                return { success: false, error: errorMessage };
            }

            return { success: true };
        } catch (err) {
            return { success: false, error: "Failed to generate order" };
        }
    },

    // Get current pending order
    getCurrentOrder: async (): Promise<OrderResponse> => {
        try {
            // Note: The backend GetOrder function doesn't use the order_id parameter properly,
            // it just gets the latest pending order for the user
            const response = await fetch(`${API_BASE_URL}/orders`, {
                method: "GET",
                headers: {
                    "Content-Type": "application/json",
                    ...authHelpers.getAuthHeader()
                }
            });

            if (!response.ok) {
                const errorData = await response.json();
                const errorMessage = errorData.error || "Failed to get current order.";                
                return { success: false, error: errorMessage };
            }

            const data: Order = await response.json();
            return { success: true, data };
        } catch (err) {
            return { success: false, error: "Failed to get current order" };
        }
    },

    // Process payment for order
    payForOrder: async (payment_method: string, transaction_id?: string): Promise<CartResponse> => {
        try {
            const response = await fetch(`${API_BASE_URL}/orders/pay`, {
                method: "POST",
                headers: {
                    "Content-Type": "application/json",
                    ...authHelpers.getAuthHeader()
                },
                body: JSON.stringify({
                    payment_method,
                    transaction_id
                })
            });

            if (!response.ok) {
                const errorData = await response.json();
                const errorMessage = errorData.error || "Failed to process payment.";                
                return { success: false, error: errorMessage };
            }

            return { success: true };
        } catch (err) {
            return { success: false, error: "Failed to process payment" };
        }
    },

    // Get receipts (order history) with pagination
    getReceipts: async (limit: number = 20, offset: number = 0): Promise<ReceiptsResponse> => {
        try {
            const params = new URLSearchParams({
                limit: limit.toString(),
                offset: offset.toString()
            });

            const response = await fetch(`${API_BASE_URL}/receipts?${params}`, {
                method: "GET",
                headers: {
                    "Content-Type": "application/json",
                    ...authHelpers.getAuthHeader()
                }
            });

            if (!response.ok) {
                const errorData = await response.json();
                const errorMessage = errorData.error || "Failed to get receipts.";                
                return { success: false, error: errorMessage };
            }

            const data: Receipt[] = await response.json();
            return { success: true, data };
        } catch (err) {
            return { success: false, error: "Failed to get receipts" };
        }
    }
};

// Create reactive stores for cart and current order
export const cartStore = writable<Cart | null>(null);
export const currentOrderStore = writable<Order | null>(null);

// Helper functions to update stores
export const updateCartStore = async () => {
    const result = await cartHelpers.fetchCart();
    if (result.success && result.data) {
        cartStore.set(result.data);
    }
};

export const updateCurrentOrderStore = async () => {
    const result = await cartHelpers.getCurrentOrder();
    if (result.success && result.data) {
        currentOrderStore.set(result.data);
    }
};
