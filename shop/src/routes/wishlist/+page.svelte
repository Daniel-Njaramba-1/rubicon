<script lang="ts">
    import { onMount } from "svelte";
    import * as Card from "$lib/components/ui/card/index";
    import { Button } from "$lib/components/ui/button/index";
    import { Eye, ChevronLeft, ChevronRight } from "lucide-svelte";

    import { wishlist, productHelpers, isLoading, error } from "$lib/stores/product";
    import { cartHelpers } from "$lib/stores/order";

    let currentPage = $state<number>(1);
    let perPage = $state<number>(12);

    onMount(async () => {
        await productHelpers.fetchWishlist(currentPage, perPage);
    });

    async function handlePrev() {
        if (currentPage > 1) {
            currentPage -= 1;
            await productHelpers.fetchWishlist(currentPage, perPage);
        }
    }

    async function handleNext() {
        if ($wishlist?.has_next) {
            currentPage += 1;
            await productHelpers.fetchWishlist(currentPage, perPage);
        }
    }

    function handleView(productId: number) {
        window.location.href = `/products/${productId}`;
    }

    async function handleAddToCart(e: Event, productId: number) {
        e.stopPropagation();
        const res = await cartHelpers.addItemToCart(productId, 1);
        if (!res.success) alert(res.error || "Failed to add to cart");
        else alert("Added to cart");
    }
</script>

<div class="container mx-auto py-8 px-4">
    <div class="flex items-center justify-between mb-6">
        <h1 class="text-2xl font-bold">Wishlist</h1>
        <div class="flex gap-2">
            <Button variant="outline" onclick={handlePrev} disabled={currentPage === 1}>
                <ChevronLeft class="w-4 h-4 mr-1" /> Prev
            </Button>
            <Button variant="outline" onclick={handleNext} disabled={!$wishlist?.has_next}>
                Next <ChevronRight class="w-4 h-4 ml-1" />
            </Button>
        </div>
    </div>

    {#if $isLoading && !$wishlist}
        <div class="flex justify-center items-center h-32">
            <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-gray-900"></div>
        </div>
    {:else if $error}
        <div class="border border-red-300 bg-red-50 p-4 rounded-lg text-red-800">{$error}</div>
    {:else if !$wishlist || !$wishlist.cards || $wishlist.cards.length === 0}
        <div class="text-gray-600">No products in your wishlist yet.</div>
    {:else}
        <div class="bg-white shadow-md rounded-lg overflow-hidden">
            <div class="grid grid-cols-1 sm:grid-cols-2 md:grid-cols-3 lg:grid-cols-4 gap-6 p-6">
                {#each $wishlist.cards as product (product.product_id)}
                    <Card.Root class="flex flex-col h-full shadow hover:shadow-lg transition cursor-pointer" onclick={() => handleView(product.product_id)}>
                        <div class="relative h-48 w-full overflow-hidden rounded-t-lg bg-gray-100">
                            {#if product.image_url}
                                <img src={product.image_url} alt={product.product_name} class="object-cover w-full h-full" />
                            {:else}
                                <div class="w-full h-full bg-gray-200 flex items-center justify-center text-gray-500">No image</div>
                            {/if}
                        </div>
                        <Card.Content class="flex-1 flex flex-col p-4">
                            <div class="flex-1">
                                <h3 class="font-semibold text-lg truncate">{product.product_name}</h3>
                                <div class="text-sm text-gray-500 truncate">{product.brand_name} • {product.category_name}</div>
                            </div>
                            <div class="mt-4 flex items-center justify-between">
                                <span class="font-bold text-primary">Ksh{product.base_price}</span>
                                <span class="text-xs">Stock: {product.quantity}</span>
                            </div>
                        </Card.Content>
                        <Card.Footer class="flex gap-2 p-4 pt-0">
                            <Button
                                variant="ghost"
                                size="sm"
                                onclick={(e) => { e.stopPropagation(); handleView(product.product_id); }}
                                class="h-8 w-8 p-0"
                                aria-label="View"
                            >
                                <Eye class="h-4 w-4" />
                            </Button>
                            <Button variant="default" size="sm" onclick={(e) => handleAddToCart(e, product.product_id)}>
                                Add to cart
                            </Button>
                        </Card.Footer>
                    </Card.Root>
                {/each}
            </div>
        </div>
        <div class="mt-4 text-center text-sm text-gray-500">
            Page {currentPage} {#if $wishlist?.total_pages}of {$wishlist.total_pages}{/if}
        </div>
    {/if}
</div>
