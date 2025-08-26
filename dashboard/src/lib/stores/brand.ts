import { writable } from "svelte/store";
import { authHelpers } from "./auth";

export interface Brand {
    id: number;
    name: string;
    created_at: string;
    updated_at: string;
}

export interface BrandResponse {
    success: boolean;
    data?: Brand | Brand[];
    error?: string;
}

export const brands = writable<Brand[]>([]); 
export const isLoading = writable<boolean>(false);
export const error = writable<string | null>(null);

const API_BASE_URL = "http://localhost:8080/api/admin";

export const brandHelpers = {
    fetchBrands: async (): Promise<BrandResponse> => {
        isLoading.set(true);
        error.set(null);

        try {
            const response = await fetch(`${API_BASE_URL}/brands`, {
                method: "GET",
                headers: {
                    "Content-Type": "application/json",
                    ...authHelpers.getAuthHeader()
                },
            });

            if (!response.ok) {
                const errorData = await response.json();
                error.set(errorData.message || "Failed to fetch brands.");
                return { success: false, error: errorData.message };
            }

            const data: Brand[] = await response.json();
            brands.set(data);
            return { success: true, data };
        } catch (err) {
            console.error("Error fetching brands:", err);
            error.set("An error occurred while fetching brands.");
            return { success: false, error: "An error occurred while fetching brands." };
        } finally {
            isLoading.set(false);
        }
    },

    getBrand: async (id: number): Promise<BrandResponse> => {
        try {
            const response = await fetch(`${API_BASE_URL}/brands/${id}`, {
                method: "GET",
                headers: {
                    "Content-Type": "application/json",
                    ...authHelpers.getAuthHeader()
                },
            });

            if (!response.ok) {
                const errorData = await response.json();
                return { success: false, error: errorData.message || "Failed to fetch brand." };
            }

            const data: Brand = await response.json();
            return { success: true, data };
        } catch (err) {
            console.error("Error fetching brand:", err);
            return { success: false, error: "An error occurred while fetching the brand." };
        }
    },

    createBrand: async (name: string): Promise<BrandResponse> => {
        try {
            const response = await fetch(`${API_BASE_URL}/brands`, {
                method: "POST",
                headers: {
                    "Content-Type": "application/json",
                    ...authHelpers.getAuthHeader()
                },
                body: JSON.stringify({ name }),
            });

            if (!response.ok) {
                const errorData = await response.json();
                return { success: false, error: errorData.message || "Failed to create brand." };
            }

            const data: Brand = await response.json();
            return { success: true, data };
        } catch (err) {
            console.error("Error creating brand:", err);
            return { success: false, error: "An error occurred while creating the brand." };
        }
    },

    updateBrand: async (id: number, name: string): Promise<BrandResponse> => {
        try {
            const response = await fetch(`${API_BASE_URL}/brands/${id}`, {
                method: "PUT",
                headers: {
                    "Content-Type": "application/json",
                    ...authHelpers.getAuthHeader()
                },
                body: JSON.stringify({ id, name }),
            });

            if (!response.ok) {
                const errorData = await response.json();
                return { success: false, error: errorData.message || "Failed to update brand." };
            }

            const data: Brand = await response.json();
            return { success: true, data };
        } catch (err) {
            console.error("Error updating brand:", err);
            return { success: false, error: "An error occurred while updating the brand." };
        }
    },

    // Delete a brand
    deleteBrand: async (id: number): Promise<BrandResponse> => {
        try {
            const response = await fetch(`${API_BASE_URL}/brands/${id}`, {
                method: "DELETE",
                headers: {
                    "Content-Type": "application/json",
                    ...authHelpers.getAuthHeader()
                },
            });

            if (!response.ok) {
                const errorData = await response.json();
                return { success: false, error: errorData.message || "Failed to delete brand." };
            }

            return { success: true };
        } catch (err) {
            console.error("Error deleting brand:", err);
            return { success: false, error: "An error occurred while deleting the brand." };
        }
    },
};