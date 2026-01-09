<script lang="ts">
    import { onMount } from "svelte";
    import { goto } from "$app/navigation";

    import * as Card from "$lib/components/ui/card/index";    
    import { Button } from "$lib/components/ui/button/index";
    import { Badge } from "$lib/components/ui/badge/index";
    
    import { ShoppingCart, Package, Timer, Percent } from "lucide-svelte";

    import { productHelpers, isLoading, error } from "$lib/stores/product";
    import { cartHelpers } from "$lib/stores/order";

    // Base URL for product images
    const imageBaseUrl = "http://localhost:8080/assets/products/";

    interface ShopProductBundle {
        bundle_id: number; // Changed from 'id' to 'bundle_id'
        products: BundleProduct[];
        discount_percentage: number;
        original_total: number;
        discount_amount: number;
        final_total: number;
        is_active: boolean;
        expires_at?: string;
        created_at: string;
    }

    interface BundleProduct {
        product_id: number; 
        product_name: string; 
        image_url?: string | null; 
        base_price: number | null; 
    }
    

    let bundles: ShopProductBundle[] = $state([]);
    let loading = $state(false);
    let errorMessage = $state("");

    // Fetch bundles on component mount
    onMount(async () => {
        await fetchBundles();
    });

    async function fetchBundles() {
        loading = true;
        errorMessage = "";

        const result = await productHelpers.fetchBundles();
        
        if (result.success && result.data) {
            bundles = result.data;
        } else {
            errorMessage = result.error || "Failed to load bundles";
        }
        
        loading = false;
    }

    function formatPrice(price: number): string {
        return new Intl.NumberFormat('en-KE', {
            style: 'currency',
            currency: 'KES'
        }).format(price);
    }

    function formatDate(dateString: string): string {
        return new Date(dateString).toLocaleDateString('en-KE', {
            year: 'numeric',
            month: 'short',
            day: 'numeric',
            hour: '2-digit',
            minute: '2-digit'
        });
    }

    function isExpiringSoon(expiresAt?: string): boolean {
        if (!expiresAt) return false;
        const expires = new Date(expiresAt);
        const now = new Date();
        const hoursUntilExpiry = (expires.getTime() - now.getTime()) / (1000 * 60 * 60);
        return hoursUntilExpiry <= 24 && hoursUntilExpiry > 0;
    }

    function isExpired(expiresAt?: string): boolean {
        if (!expiresAt) return false;
        return new Date(expiresAt) <= new Date();
    }

    async function addBundleToCart(bundle: ShopProductBundle) {
        const result = await cartHelpers.addBundleToCart(bundle.bundle_id);
        
        if (result.success) {
            console.log(`Added bundle ${bundle.bundle_id} to cart`);
        } else {
        console.error(`Failed to add bundle to cart: ${result.error}`);
        }
    }

    function viewProduct(productId: number) {
        goto(`/products/${productId}`);
    }
</script>

<div class="container mx-auto px-4 py-8">
    <div class="flex items-center gap-3 mb-8">
        <Package class="h-8 w-8 text-primary" />
        <h1 class="text-3xl font-bold">Product Bundles</h1>
    </div>

    {#if loading}
        <div class="flex justify-center items-center py-12">
            <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-primary"></div>
        </div>
    {:else if errorMessage}
        <Card.Root class="border-destructive">
            <Card.Content class="pt-6">
                <div class="text-center text-destructive">
                    <p class="font-semibold">Error loading bundles</p>
                    <p class="text-sm mt-1">{errorMessage}</p>
                    <Button 
                        onclick={fetchBundles} 
                        variant="outline" 
                        size="sm" 
                        class="mt-4"
                    >
                        Try Again
                    </Button>
                </div>
            </Card.Content>
        </Card.Root>
    {:else if bundles.length === 0}
        <Card.Root>
            <Card.Content class="pt-6">
                <div class="text-center text-muted-foreground">
                    <Package class="h-16 w-16 mx-auto mb-4 opacity-50" />
                    <p class="text-xl font-semibold mb-2">No bundles available</p>
                    <p>Check back later for exciting product bundles and deals!</p>
                </div>
            </Card.Content>
        </Card.Root>
    {:else}
        <div class="grid gap-6 md:grid-cols-2 lg:grid-cols-3">
            {#each bundles as bundle (bundle.bundle_id)}
                <Card.Root class="overflow-hidden transition-all hover:shadow-lg {isExpired(bundle.expires_at) ? 'opacity-50' : ''}">
                    <Card.Header class="pb-3">
                        <div class="flex items-center justify-between">
                            <Badge variant="secondary" class="flex items-center gap-1">
                                <Percent class="h-3 w-3" />
                                {bundle.discount_percentage.toFixed(0)}% OFF
                            </Badge>
                            
                            {#if bundle.expires_at}
                                {#if isExpired(bundle.expires_at)}
                                    <Badge variant="destructive">Expired</Badge>
                                {:else if isExpiringSoon(bundle.expires_at)}
                                    <Badge variant="outline" class="text-orange-600 border-orange-600 flex items-center gap-1">
                                        <Timer class="h-3 w-3" />
                                        Expires Soon
                                    </Badge>
                                {/if}
                            {/if}
                        </div>
                        
                        <Card.Title class="text-lg">
                            Bundle #{bundle.bundle_id}
                        </Card.Title>
                    </Card.Header>
                    
                    <Card.Content class="space-y-4">
                        <div class="grid gap-2">
                            {#each bundle.products as product}
                                <a 
                                    href="/products/{product.product_id}"
                                    class="flex items-center gap-3 p-2 rounded-lg border bg-card/50 hover:bg-card cursor-pointer transition-colors no-underline"
                                >
                                    {#if product.image_url}
                                        <img 
                                            src="{imageBaseUrl}{product.image_url}" 
                                            alt={product.product_name} 
                                            class="w-12 h-12 object-cover rounded"
                                        />
                                    {:else}
                                        <div class="w-12 h-12 bg-muted rounded flex items-center justify-center">
                                            <Package class="h-6 w-6 text-muted-foreground" />
                                        </div>
                                    {/if}
                                    <div class="flex-1 min-w-0">
                                        <p class="font-medium text-sm truncate">{product.product_name}</p> 
                                        {#if product.base_price != null}
                                            <p class="text-xs text-muted-foreground">{formatPrice(product.base_price)}</p>
                                        {/if}
                                    </div>
                                </a>
                            {/each}
                        </div>
                    </Card.Content>
                    
                    <Card.Footer>
                        <Button 
                            onclick={() => addBundleToCart(bundle)}
                            disabled={isExpired(bundle.expires_at)}
                            class="w-full flex items-center gap-2"
                        >
                            <ShoppingCart class="h-4 w-4" />
                            {isExpired(bundle.expires_at) ? 'Bundle Expired' : 'Add Bundle to Cart'}
                        </Button>
                    </Card.Footer>
                </Card.Root>
            {/each}
        </div>
    {/if}
</div>

<style>
    .container {
        max-width: 1200px;
    }
</style>