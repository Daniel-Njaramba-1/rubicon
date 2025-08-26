<script lang="ts">
    import { onMount } from "svelte";
    import { goto } from "$app/navigation";

    import * as Card from "$lib/components/ui/card/index";
    import * as Pagination from "$lib/components/ui/pagination/index";
    
    import { Button } from "$lib/components/ui/button/index";
    import { Input } from "$lib/components/ui/input/index";

    import { Search, Eye, ChevronLeft, ChevronRight } from "lucide-svelte";
    import { MediaQuery } from "svelte/reactivity";

    import { productHelpers, productPage, isLoading, error, type ShopProductCard } from "$lib/stores/product";
    import { cartHelpers } from "$lib/stores/order";

    // Pagination and filtering state
    let currentPage = $state<number>(1);
    let totalCount = $state<number>(0);
    let perPage = $state<number>(12);
    let searchQuery = $state<string>("");

    // Media query for responsive pagination
    const isDesktop = new MediaQuery("(min-width: 768px)");
    const paginationSiblingCount = $derived(isDesktop.current ? 1 : 0);

    // Debounced search to avoid too many API calls
    let searchTimeout: ReturnType<typeof setTimeout>;
    
    $effect(() => {
        clearTimeout(searchTimeout);
        searchTimeout = setTimeout(() => {
            currentPage = 1;
            fetchProducts();
        }, 300);
    })

    onMount(async () => {
        await fetchProducts();
    });

    async function fetchProducts() {
        const response = await productHelpers.fetchProductCards(currentPage, perPage, {
            search: searchQuery || undefined
        });
        if (response.success && response.data) {
            totalCount = response.data.total || 0;
            perPage = response.data.per_page || perPage;
        } else if (!response.success) {
            console.error("Failed to fetch products: ", response.error);
        }
    }

    function handlePageChange(page: number) {
        currentPage = page;
        fetchProducts();
    }

    function clearFilters() {
        searchQuery = "";
        currentPage = 1;
        fetchProducts();
    }

    function handleViewProduct(product: ShopProductCard) {
        goto(`/products/${product.product_id}`);
    }

    async function handleAddToCart(e: Event, product: ShopProductCard) {
        e.stopPropagation();
        const res = await cartHelpers.addItemToCart(product.product_id, 1);
        if (!res.success) {
            alert(res.error || "Failed to add to cart");
        } else {
            alert("Added to cart");
        }
    }

    async function handleAddToWishlist(e: Event, product: ShopProductCard) {
        e.stopPropagation();
        const res = await productHelpers.addToWishlist(product.product_id);
        if (!res.success) {
            alert(res.error || "Failed to add to wishlist");
        } else {
            alert(res.message || "Added to wishlist");
        }
    }
</script>

<div class="container mx-auto py-8 px-4">
    <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4 mb-6">
        <h2 class="text-2xl font-bold">Products</h2>
    </div>
    
    <!-- Search and Filters -->
    <div class="mb-6 space-y-4">
        <div class="flex flex-col sm:flex-row gap-4">
            <div class="relative flex-1">
                <Search class="absolute left-3 top-3 h-4 w-4 text-gray-500" />
                <Input
                    id="search"
                    type="search"
                    placeholder="Search products..."
                    class="pl-10"
                    bind:value={searchQuery}
                />
            </div>
            
            <div class="flex gap-2">
                <Button variant="outline" onclick={clearFilters}>
                    Clear
                </Button>
            </div>
        </div>
        
        {#if searchQuery}
            <div class="text-sm text-gray-600">
                Showing {($productPage?.cards?.length ?? 0)} of {totalCount} products
                {#if searchQuery}for "{searchQuery}"{/if}
            </div>
        {/if}
    </div>
    
    {#if $isLoading && (!$productPage || ($productPage.cards?.length ?? 0) === 0)}
        <div class="flex justify-center items-center h-48">
            <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-gray-900"></div>
        </div>
    {:else if $error}
        <div class="border border-red-300 bg-red-50 p-4 rounded-lg text-red-800">
            Error: {$error}
        </div>
    {:else if !$productPage || !$productPage.cards || $productPage.cards.length === 0}
        <div class="text-center py-12">
            <div class="text-gray-500 text-lg mb-4">
                {searchQuery ? 'No products found matching your criteria' : 'No products found'}
            </div>
            <div class="space-y-2">
                {#if searchQuery}
                    <Button variant="outline" onclick={clearFilters}>
                        Clear filters
                    </Button>
                {/if}
            </div>
        </div>
    {:else}        
        <div class="bg-white shadow-md rounded-lg overflow-hidden">
            <div class="grid grid-cols-1 sm:grid-cols-2 md:grid-cols-3 lg:grid-cols-4 gap-6 p-6">
                {#each $productPage.cards as product (product.product_id)}
                    <Card.Root class="flex flex-col h-full shadow hover:shadow-lg transition cursor-pointer" onclick={() => handleViewProduct(product)}>
                        <div class="relative h-48 w-full overflow-hidden rounded-t-lg bg-gray-100">
                            <img
                                src={product.image_url}
                                alt={product.product_name}
                                class="object-cover w-full h-full"
                            />
                            {#if !product.is_available}
                                <span class="absolute top-2 right-2 bg-red-600 text-white text-xs px-2 py-1 rounded">Unavailable</span>
                            {/if}
                        </div>
                        <Card.Content class="flex-1 flex flex-col p-4">
                            <div class="flex-1">
                                <h3 class="font-semibold text-lg truncate">{product.product_name}</h3>
                                <div class="text-sm text-gray-500 truncate">{product.brand_name} &bull; {product.category_name}</div>
                            </div>
                            <div class="mt-4 flex items-center justify-between">
                                <span class="font-bold text-primary">${product.base_price}</span>
                                <span class={product.quantity !== null && product.quantity <= 10 ? 'text-red-600 font-medium text-xs' : 'text-xs'}>
                                    Stock: {product.quantity}
                                </span>
                            </div>
                            <div class="mt-2 flex items-center gap-2 text-sm">
                                <span class="text-yellow-500">★</span>
                                <span>{product.average_rating ?? 0}</span>
                            </div>
                        </Card.Content>
                        <Card.Footer class="flex gap-2 p-4 pt-0">
                            <Button
                                variant="ghost"
                                size="sm"
                                onclick={(e) => { e.stopPropagation(); handleViewProduct(product); }}
                                class="h-8 w-8 p-0"
                                aria-label="View"
                            >
                                <Eye class="h-4 w-4" />
                            </Button>
                            <Button
                                variant="default"
                                size="sm"
                                onclick={(e) => handleAddToCart(e, product)}
                            >
                                Add to cart
                            </Button>
                            <Button
                                variant="outline"
                                size="sm"
                                onclick={(e) => handleAddToWishlist(e, product)}
                            >
                                Wishlist
                            </Button>
                        </Card.Footer>
                    </Card.Root>
                {/each}
            </div>
        </div>
        
        <!-- Pagination -->
        {#if totalCount > perPage}
            <div class="mt-8 flex justify-center">
                <Pagination.Root 
                    count={totalCount} 
                    {perPage} 
                    siblingCount={paginationSiblingCount}
                    page={currentPage}
                    onPageChange={handlePageChange}
                >
                    {#snippet children({ pages, currentPage: paginationCurrentPage })}
                        <Pagination.Content>
                            <Pagination.Item>
                                <Pagination.PrevButton>
                                    <ChevronLeft class="size-4" />
                                    <span class="hidden sm:block">Previous</span>
                                </Pagination.PrevButton>
                            </Pagination.Item>
                            {#each pages as page (page.key)}
                                {#if page.type === "ellipsis"}
                                    <Pagination.Item>
                                        <Pagination.Ellipsis />
                                    </Pagination.Item>
                                {:else}
                                    <Pagination.Item>
                                        <Pagination.Link {page} isActive={paginationCurrentPage === page.value}>
                                            {page.value}
                                        </Pagination.Link>
                                    </Pagination.Item>
                                {/if}
                            {/each}
                            <Pagination.Item>
                                <Pagination.NextButton>
                                    <span class="hidden sm:block">Next</span>
                                    <ChevronRight class="size-4" />
                                </Pagination.NextButton>
                            </Pagination.Item>
                        </Pagination.Content>
                    {/snippet}
                </Pagination.Root>
            </div>
        {/if}
        
        <!-- Results info -->
        <div class="mt-4 text-center text-sm text-gray-500">
            Showing {Math.min((currentPage - 1) * perPage + 1, totalCount)} to {Math.min(currentPage * perPage, totalCount)} of {totalCount} products
        </div>
    {/if}
</div>
