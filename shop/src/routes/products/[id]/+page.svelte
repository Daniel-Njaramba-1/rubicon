<script lang="ts">
    import { onMount, onDestroy } from "svelte";
    import { page } from "$app/stores";

    import * as Card from "$lib/components/ui/card/index";
    import * as Tabs from "$lib/components/ui/tabs/index";
    import * as Carousel from "$lib/components/ui/carousel/index";

    import { Button } from "$lib/components/ui/button/index";

    import { Star } from "lucide-svelte";

    import { productDetails, productHelpers, isLoading, error, type ShopProductDetails } from "$lib/stores/product";
    import { cartHelpers } from "$lib/stores/order";

    let productId: number | null = null;
    let details: ShopProductDetails | null = null;

    // Interaction tracking
    let pageStartMs = 0;
    let timeOnImagesMs = 0;
    let timeOnReviewsMs = 0;
    let imagesHoverStart: number | null = null;
    let reviewsHoverStart: number | null = null;
    let imagesViewedCount = 0;

    $effect(() => {
        details = $productDetails;
    });

    onMount(async () => {
        const params = $page.params as { id: string };
        const maybeId = Number(params.id);
        productId = Number.isFinite(maybeId) ? maybeId : productHelpers.extractIdFromSlug(params.id);

        if (productId == null) {
            console.error("Invalid product id");
            return;
        }

        pageStartMs = Date.now();

        await productHelpers.getProductDetails(productId);
    });

    onDestroy(async () => {
        if (!productId) return;
        // Close any ongoing hovers
        if (imagesHoverStart) {
            timeOnImagesMs += Date.now() - imagesHoverStart;
            imagesHoverStart = null;
        }
        if (reviewsHoverStart) {
            timeOnReviewsMs += Date.now() - reviewsHoverStart;
            reviewsHoverStart = null;
        }
        const totalTime = Date.now() - pageStartMs;
        await productHelpers.trackProductPageInteraction(productId, {
            time_spent_on_reviews: Math.round(timeOnReviewsMs / 1000),
            time_spent_on_images: Math.round(timeOnImagesMs / 1000),
            total_time_spent: Math.round(totalTime / 1000),
            images_viewed_count: imagesViewedCount
        });
    });

    function handleImagesMouseEnter() {
        imagesHoverStart = Date.now();
    }
    function handleImagesMouseLeave() {
        if (imagesHoverStart) {
            timeOnImagesMs += Date.now() - imagesHoverStart;
            imagesHoverStart = null;
        }
    }

    function handleReviewsMouseEnter() {
        reviewsHoverStart = Date.now();
    }
    function handleReviewsMouseLeave() {
        if (reviewsHoverStart) {
            timeOnReviewsMs += Date.now() - reviewsHoverStart;
            reviewsHoverStart = null;
        }
    }

    function handleImageViewed() {
        imagesViewedCount += 1;
    }

    async function handleAddToCart() {
        if (!details) return;
        const res = await cartHelpers.addItemToCart(details.id, 1);
        if (!res.success) alert(res.error || "Failed to add to cart");
        else alert("Added to cart");
    }

    async function handleAddToWishlist() {
        if (!details) return;
        const res = await productHelpers.addToWishlist(details.id);
        if (!res.success) alert(res.error || "Failed to add to wishlist");
        else alert(res.message || "Added to wishlist");
    }
</script>

<div class="container mx-auto py-8 px-4">
    {#if $isLoading && !$productDetails}
        <div class="flex justify-center items-center h-48">
            <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-gray-900"></div>
        </div>
    {:else if $error}
        <div class="border border-red-300 bg-red-50 p-4 rounded-lg text-red-800">
            Error: {$error}
        </div>
    {:else if $productDetails}
        <Card.Root class="mb-6">
            <Card.Content class="p-6">
                <div class="grid grid-cols-1 md:grid-cols-3 gap-6">
                    <!-- Images carousel -->
                    <div class="w-full overflow-hidden rounded-md" onmouseenter={handleImagesMouseEnter} onmouseleave={handleImagesMouseLeave}>
                        <Carousel.Root>
                            <Carousel.Content>
                                <Carousel.Item on:click={handleImageViewed}>
                                    {#if $productDetails.image_url}
                                        <img
                                            src={$productDetails.image_url}
                                            alt={$productDetails.name}
                                            class="w-full aspect-square rounded-md object-cover shadow-sm"
                                        />
                                    {:else}
                                        <div class="w-full aspect-square bg-gray-200 rounded-md flex items-center justify-center">
                                            <span class="text-gray-500">No image available</span>
                                        </div>
                                    {/if}
                                </Carousel.Item>
                            </Carousel.Content>
                            <Carousel.Previous />
                            <Carousel.Next />
                        </Carousel.Root>
                    </div>

                    <!-- Details -->
                    <div class="md:col-span-2 space-y-4">
                        <div class="flex items-start justify-between gap-4">
                            <div>
                                <h1 class="text-2xl font-bold">{$productDetails.name}</h1>
                                <div class="text-sm text-gray-500">{$productDetails.brand_name} • {$productDetails.category_name}</div>
                            </div>
                            <div class="text-right">
                                <div class="text-2xl font-bold">${$productDetails.discounted_price ?? $productDetails.base_price}</div>
                                {#if $productDetails.has_discount && $productDetails.discounted_price}
                                    <div class="text-sm text-gray-500 line-through">${$productDetails.base_price}</div>
                                {/if}
                            </div>
                        </div>

                        <div class="flex items-center gap-3">
                            <span class="inline-flex items-center gap-1 text-yellow-600">
                                <Star class="w-4 h-4" />
                                <span>{$productDetails.average_rating ?? 0}</span>
                            </span>
                            <span class="text-sm text-gray-500">({$productDetails.review_count ?? 0} reviews)</span>
                            <span class={`px-2 py-1 rounded-full text-sm ${$productDetails.in_stock ? 'bg-green-100 text-green-800' : 'bg-red-100 text-red-800'}`}>
                                {$productDetails.in_stock ? 'In stock' : 'Out of stock'}
                            </span>
                        </div>

                        <div class="flex gap-2">
                            <Button onclick={handleAddToCart}>Add to cart</Button>
                            <Button variant="outline" onclick={handleAddToWishlist}>Wishlist</Button>
                        </div>

                        <Tabs.Root value="description">
                            <Tabs.List>
                                <Tabs.Trigger value="description">Description</Tabs.Trigger>
                                <Tabs.Trigger value="reviews">Reviews</Tabs.Trigger>
                            </Tabs.List>
                            <Tabs.Content value="description" class="pt-4">
                                <p class="text-sm">{$productDetails.description}</p>
                            </Tabs.Content>
                            <Tabs.Content value="reviews" class="pt-4" on:mouseenter={handleReviewsMouseEnter} on:mouseleave={handleReviewsMouseLeave}>
                                {#if $productDetails.reviews && $productDetails.reviews.length > 0}
                                    <div class="space-y-4">
                                        {#each $productDetails.reviews as r (r.id)}
                                            <div class="border rounded-md p-4">
                                                <div class="flex items-center justify-between">
                                                    <div class="flex items-center gap-2">
                                                        <Star class="w-4 h-4 text-yellow-600" />
                                                        <span class="font-medium">{r.rating}/5</span>
                                                    </div>
                                                    <span class="text-xs text-gray-500">{new Date(r.created_at).toLocaleDateString()}</span>
                                                </div>
                                                {#if r.comment}
                                                    <p class="mt-2 text-sm">{r.comment}</p>
                                                {/if}
                                            </div>
                                        {/each}
                                    </div>
                                {:else}
                                    <div class="text-sm text-gray-500">No reviews yet.</div>
                                {/if}
                            </Tabs.Content>
                        </Tabs.Root>
                    </div>
                </div>
            </Card.Content>
        </Card.Root>
    {:else}
        <div class="text-sm text-gray-500">Product not found.</div>
    {/if}
</div>