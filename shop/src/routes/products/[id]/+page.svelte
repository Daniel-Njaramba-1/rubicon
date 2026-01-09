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

    let productId = $state<number | null> (null);
    let searchId = $state<number | null>(null);
    let details: ShopProductDetails | null = null;

    // Interaction tracking
    let pageStartMs = 0;
    let timeOnImagesMs = 0;
    let timeOnReviewsMs = 0;
    let imagesHoverStart: number | null = null;
    let reviewsHoverStart: number | null = null;
    let imagesViewedCount = 0;

    // Intersection Observer refs
    let imagesContainer = $state<HTMLElement>();
    let reviewsContainer = $state<HTMLElement>();
    let imagesObserver: IntersectionObserver;
    let reviewsObserver: IntersectionObserver;

    // Track if sections are currently in view
    let imagesInView = false;
    let reviewsInView = false;
    let imagesViewStart: number | null = null;
    let reviewsViewStart: number | null = null;

    $effect(() => {
        details = $productDetails;
    });

    onMount(async () => {
        const params = $page.params as { id: string };
        const urlSearchParams = $page.url.searchParams;
        
        // Extract product ID from URL params
        const maybeId = Number(params.id);
        productId = Number.isFinite(maybeId) ? maybeId : productHelpers.extractIdFromSlug(params.id);

        // Extract search_id from URL query parameters
        const searchIdParam = urlSearchParams.get('search_id');
        if (searchIdParam) {
            const maybeSearchId = Number(searchIdParam);
            if (Number.isFinite(maybeSearchId)) {
                searchId = maybeSearchId;
                console.log("Search ID detected:", searchId);
            }
        }

        if (productId == null) {
            console.error("Invalid product id");
            return;
        }

        pageStartMs = Date.now();
        console.log("Page started at:", new Date(pageStartMs).toISOString());

        // Record search click if we have both search_id and product_id
        if (searchId && productId) {
            console.log("Recording search click for search_id:", searchId, "product_id:", productId);
            const clickResult = await productHelpers.recordSearchClick(searchId, productId);
            if (clickResult.success) {
                console.log("Search click recorded successfully:", clickResult.message);
            } else {
                console.warn("Failed to record search click:", clickResult.error);
            }
        }

        await productHelpers.getProductDetails(productId);

        // Set up intersection observers after content loads
        setupIntersectionObservers();
    });

    onDestroy(async () => {
        if (!productId) return;
        
        // Clean up observers
        if (imagesObserver) imagesObserver.disconnect();
        if (reviewsObserver) reviewsObserver.disconnect();
        
        // Close any ongoing hovers
        if (imagesHoverStart) {
            timeOnImagesMs += Date.now() - imagesHoverStart;
            imagesHoverStart = null;
        }
        if (reviewsHoverStart) {
            timeOnReviewsMs += Date.now() - reviewsHoverStart;
            reviewsHoverStart = null;
        }

        // Close any ongoing views
        if (imagesInView && imagesViewStart) {
            timeOnImagesMs += Date.now() - imagesViewStart;
        }
        if (reviewsInView && reviewsViewStart) {
            timeOnReviewsMs += Date.now() - reviewsViewStart;
        }

        const totalTime = Date.now() - pageStartMs;
        
        const metrics = {
            time_spent_on_reviews: Math.round(timeOnReviewsMs / 1000),
            time_spent_on_images: Math.round(timeOnImagesMs / 1000),
            total_time_spent: Math.round(totalTime / 1000),
            images_viewed_count: imagesViewedCount
        };

        // Console log for debugging
        console.log("Final metrics:", metrics);
        console.log("Total time on images:", Math.round(timeOnImagesMs / 1000) + "s");
        console.log("Total time on reviews:", Math.round(timeOnReviewsMs / 1000) + "s"); 
        console.log("Total page time:", Math.round(totalTime / 1000) + "s");
        console.log("Images viewed:", imagesViewedCount);

        // Send to backend
        await productHelpers.trackProductPageInteraction(productId, metrics);
    });

    function setupIntersectionObservers() {
        // Observer for images section
        imagesObserver = new IntersectionObserver(
            (entries) => {
                entries.forEach((entry) => {
                    if (entry.isIntersecting) {
                        if (!imagesInView) {
                            imagesInView = true;
                            imagesViewStart = Date.now();
                            console.log("Images came into view");
                        }
                    } else {
                        if (imagesInView && imagesViewStart) {
                            timeOnImagesMs += Date.now() - imagesViewStart;
                            imagesInView = false;
                            imagesViewStart = null;
                            console.log("Images left view, total time so far:", Math.round(timeOnImagesMs / 1000) + "s");
                        }
                    }
                });
            },
            { threshold: 0.5 } // 50% of the element must be visible
        );

        // Observer for reviews section
        reviewsObserver = new IntersectionObserver(
            (entries) => {
                entries.forEach((entry) => {
                    if (entry.isIntersecting) {
                        if (!reviewsInView) {
                            reviewsInView = true;
                            reviewsViewStart = Date.now();
                            console.log("Reviews came into view");
                        }
                    } else {
                        if (reviewsInView && reviewsViewStart) {
                            timeOnReviewsMs += Date.now() - reviewsViewStart;
                            reviewsInView = false;
                            reviewsViewStart = null;
                            console.log("Reviews left view, total time so far:", Math.round(timeOnReviewsMs / 1000) + "s");
                        }
                    }
                });
            },
            { threshold: 0.5 }
        );

        // Start observing when elements are available
        if (imagesContainer) {
            imagesObserver.observe(imagesContainer);
        }
        if (reviewsContainer) {
            reviewsObserver.observe(reviewsContainer);
        }
    }

    function handleImagesMouseEnter() {
        imagesHoverStart = Date.now();
        console.log("Mouse entered images area");
    }
    
    function handleImagesMouseLeave() {
        if (imagesHoverStart) {
            const hoverTime = Date.now() - imagesHoverStart;
            timeOnImagesMs += hoverTime;
            imagesHoverStart = null;
            console.log("Mouse left images area, hover duration:", Math.round(hoverTime / 1000) + "s");
        }
    }

    function handleReviewsMouseEnter() {
        reviewsHoverStart = Date.now();
        console.log("Mouse entered reviews area");
    }
    
    function handleReviewsMouseLeave() {
        if (reviewsHoverStart) {
            const hoverTime = Date.now() - reviewsHoverStart;
            timeOnReviewsMs += hoverTime;
            reviewsHoverStart = null;
            console.log("Mouse left reviews area, hover duration:", Math.round(hoverTime / 1000) + "s");
        }
    }

    function handleImageViewed() {
        imagesViewedCount += 1;
        console.log("Image viewed, total count:", imagesViewedCount);
    }

    function handleCarouselChange() {
        // This can be called when carousel slides change
        imagesViewedCount += 1;
        console.log("Carousel changed, image count:", imagesViewedCount);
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
    {#if searchId}
        <div class="mb-4 p-3 bg-blue-50 border border-blue-200 rounded-lg">
            <div class="text-sm text-blue-700">
                Arrived from search (ID: {searchId}) - click has been recorded for analytics
            </div>
        </div>
    {/if}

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
                    <div 
                        role="group"
                        bind:this={imagesContainer}
                        class="w-full overflow-hidden rounded-md" 
                        onmouseenter={handleImagesMouseEnter} 
                        onmouseleave={handleImagesMouseLeave}
                    >
                        <Carousel.Root class="w-full max-w-xs">
                            <Carousel.Content>
                                <!-- Main product image -->
                                <Carousel.Item onclick={handleImageViewed}>
                                    <div class="p-1">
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
                                    </div>
                                </Carousel.Item>
                                
                                <!-- Additional placeholder images for demo -->
                                {#each Array(4) as _, i}
                                    <Carousel.Item onclick={handleImageViewed}>
                                        <div class="p-1">
                                            <div class="w-full aspect-square bg-gray-100 rounded-md flex items-center justify-center">
                                                <span class="text-gray-400">Image {i + 2}</span>
                                            </div>
                                        </div>
                                    </Carousel.Item>
                                {/each}
                            </Carousel.Content>
                            <Carousel.Previous onclick={handleCarouselChange} />
                            <Carousel.Next onclick={handleCarouselChange} />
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
                                    <div class="text-sm text-gray-500 line-through">Ksh{$productDetails.base_price}</div>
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

                        <!-- Reviews Section -->
                        <div 
                            bind:this={reviewsContainer}
                            class="mt-8"
                            role="region"
                            aria-label="Customer Reviews"
                            onmouseenter={handleReviewsMouseEnter}
                            onmouseleave={handleReviewsMouseLeave}
                        >
                            <h3 class="text-lg font-semibold mb-4">Customer Reviews</h3>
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
                        </div>
                    </div>
                </div>
            </Card.Content>
        </Card.Root>
    {:else}
        <div class="text-sm text-gray-500">Product not found.</div>
    {/if}
</div>