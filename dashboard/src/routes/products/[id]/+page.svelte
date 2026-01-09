<script lang="ts">
    import { onMount } from "svelte";
    import { goto } from "$app/navigation";
    import { page } from "$app/stores";

    import * as Dialog from "$lib/components/ui/dialog/index";
    import * as Card from "$lib/components/ui/card/index";
    import * as Select from "$lib/components/ui/select/index";
    import * as Tabs from "$lib/components/ui/tabs/index";
    import * as Table from "$lib/components/ui/table/index";
    
    import { Button } from "$lib/components/ui/button/index";
    import { Input } from "$lib/components/ui/input/index";
    import { Label } from "$lib/components/ui/label/index";
    import { Textarea } from "$lib/components/ui/textarea/index";
    import { Switch } from "$lib/components/ui/switch/index";

    import { Search, Plus, Upload, Edit, Package, DollarSign, MessageSquare, TrendingUp, SquareArrowLeft, Star, ExternalLink, Eye } from "lucide-svelte";

    import { productCards, selectedProduct, isLoading, error, productHelpers, priceRecommendations, type CreateProductRequest, type ProductCard, type ProductDetail, type PriceRecommendation, type SERPResult } from "$lib/stores/product";
    import { brands, brandHelpers, type Brand } from "$lib/stores/brand";
    import { categories, categoryHelpers, type Category } from "$lib/stores/category";

    // Base URL for product images
    const imageBaseUrl = "http://localhost:8080/assets/products/";
    let imageUrl = $state<string>("");

    // Get product ID from URL params
    const productId = parseInt($page.params.id);

    // Local state for editing
    let editName = $state<string>("");
    let editDescription = $state<string>("");
    let selectedBrandId = $state<number>(0);
    let selectedCategoryId = $state<number>(0);
    let editIsActive = $state<boolean>(true);
    let isSaving = $state<boolean>(false);

    // Image update state
    let imageFile: File | null = $state<File | null>(null);
    let imagePreview: string | null = $state<string | null>(null);
    let isUpdatingImage = $state<boolean>(false);
    let image_path = $state<string>("");

    // Restock state
    let restockQuantity = $state<number>(0);
    let isRestocking = $state<boolean>(false);
    let stock_quantity = $state<number>(0);

    // Dialog states
    let editDetailsOpen = $state<boolean>(false);
    let editImageOpen = $state<boolean>(false);
    let restockOpen = $state<boolean>(false);
    let pricingOpen = $state<boolean>(false);
    let serpResultsOpen = $state<boolean>(false);

    // SERP Results state
    let selectedPriceRecommendation = $state<PriceRecommendation | null>(null);

    // Pricing state
    let newBasePrice = $state<number>(0);
    let newRecommendedPrice = $state<number>(0);
    let newMinPrice = $state<number>(0);
    let newMaxPrice = $state<number>(0);
    let isUpdatingPricing = $state<boolean>(false);

    onMount(async () => {
        // Fetch product details
        const response = await productHelpers.getProductDetails(productId);
        if (response.success && response.data) {
            const product = response.data;
            editName = product.name;
            editDescription = product.description;
            selectedBrandId = product.brand_id;
            selectedCategoryId = product.category_id;
            editIsActive = product.is_available;
            image_path = product.image_url;
            stock_quantity = product.quantity;
            newBasePrice = product.base_price;
            newRecommendedPrice = product.recommended_price;
            newMinPrice = product.min_price;
            newMaxPrice = product.max_price;

            imageUrl = image_path ? imageBaseUrl + image_path : "";
            console.log("Image URL: ", imageUrl)

        }

        // Fetch brands and categories
        await brandHelpers.fetchBrands();
        await categoryHelpers.fetchCategories();
        
        // Fetch price recommendations
        await productHelpers.getPriceRecommendations(productId);
    });

    function handleEditDetails() {
        editDetailsOpen = true;
    }

    function handleEditImage() {
        editImageOpen = true;
    }

    function handleRestockDialog() {
        restockQuantity = 0;
        restockOpen = true;
    }

    function handlePricingDialog() {
        pricingOpen = true;
    }

    function handleViewSerpResults(priceRecommendation: PriceRecommendation) {
        selectedPriceRecommendation = priceRecommendation;
        serpResultsOpen = true;
    }

    async function handleSaveBasicInfo(event: Event) {
        event.preventDefault();
        isSaving = true;

        try {
            const response = await productHelpers.updateProductDetails(productId, {
                id: productId,
                name: editName,
                description: editDescription,
                category_id: selectedCategoryId,
                brand_id: selectedBrandId
            });

            if (response.success) {
                editDetailsOpen = false;
                alert("Product details updated successfully!");
            } else {
                alert(`Failed to update product: ${response.error}`);
            }
        } catch (err) {
            alert("An error occurred while updating the product");
        } finally {
            isSaving = false;
        }
    }

    function handleImageChange(event: Event) {
        const input = event.target as HTMLInputElement;
        if (input.files && input.files.length > 0) {
            imageFile = input.files[0];
            const reader = new FileReader();
            reader.onload = (e) => {
                imagePreview = e.target?.result as string;
            };
            reader.readAsDataURL(imageFile);
        } else {
            imageFile = null;
            imagePreview = null;
        }
    }

    async function handleUpdateImage(event: Event) {
        event.preventDefault();
        if (!imageFile) {
            alert("Please select an image first");
            return;
        }

        isUpdatingImage = true;

        try {
            const response = await productHelpers.updateProductImage(productId, imageFile);
            if (response.success) {
                editImageOpen = false;
                imageFile = null;
                imagePreview = null;
                alert("Product image updated successfully!");
            } else {
                alert(`Failed to update image: ${response.error}`);
            }
        } catch (err) {
            alert("An error occurred while updating the image");
        } finally {
            isUpdatingImage = false;
        }
    }

    async function handleRestock(event: Event) {
        event.preventDefault();
        if (restockQuantity <= 0) {
            alert("Please enter a valid quantity");
            return;
        }

        isRestocking = true;

        try {
            const response = await productHelpers.restock(productId, restockQuantity);
            if (response.success) {
                restockOpen = false;
                stock_quantity += restockQuantity;
                restockQuantity = 0;
                alert("Stock updated successfully!");
            } else {
                alert(`Failed to restock: ${response.error}`);
            }
        } catch (err) {
            alert("An error occurred while restocking");
        } finally {
            isRestocking = false;
        }
    }
    
    async function handleScraping(event: Event) {
        event.preventDefault();

        try {
            const response = await productHelpers.scrapeSERP(productId);
            if (response.success) {
                alert("product price scraped successfully");
            } else {
                alert("scraping failed")
            }
        } catch (err) {
            alert ("an error occured trying to scrape")
        } 
     }

    async function handleUpdatePricing(event: Event) {
        event.preventDefault();
        isUpdatingPricing = true;

        try {
            const response = await productHelpers.updateProductPricing(productId, {
                product_id: productId,
                base_price: newBasePrice,
                recommended_price: newRecommendedPrice,
                min_price: newMinPrice,
                max_price: newMaxPrice
            });

            if (response.success) {
                pricingOpen = false;
                alert("Pricing updated successfully!");
            } else {
                alert(`Failed to update pricing: ${response.error}`);
            }
        } catch (err) {
            alert("An error occurred while updating pricing");
        } finally {
            isUpdatingPricing = false;
        }
    }

    function formatDate(dateString: string): string {
        return new Date(dateString).toLocaleDateString();
    }

    function formatDateTime(dateString: string): string {
        return new Date(dateString).toLocaleString();
    }

    function renderStars(rating: number): string {
        return '★'.repeat(rating) + '☆'.repeat(5 - rating);
    }

    function getConfidenceColor(confidence: number | null | undefined): string {
        if (!confidence) return 'text-gray-500';
        if (confidence >= 0.8) return 'text-green-600';
        if (confidence >= 0.6) return 'text-yellow-600';
        return 'text-red-600';
    }

    function getConfidenceLabel(confidence: number | null | undefined): string {
        if (!confidence) return 'Unknown';
        if (confidence >= 0.8) return 'High';
        if (confidence >= 0.6) return 'Medium';
        return 'Low';
    }
</script>

<!-- Main Product Details Page -->
<div class="container mx-auto p-6">
    <!-- Header -->
    <div class="flex justify-between items-center mb-6">
        <div>
            <Button variant="ghost" onclick={() => goto('/products')} class="mb-2">
                <SquareArrowLeft class="h-4 w-4 mr-2" />
                Back to Products
            </Button>
            <h1 class="text-2xl font-bold">{$selectedProduct?.name || 'Product Details'}</h1>
            <p class="text-muted-foreground">{$selectedProduct?.brand_name} • {$selectedProduct?.category_name}</p>
        </div>
        <div class="flex gap-2">
            <Button variant="outline" onclick={handleScraping}>
                Scrape
            </Button>
            <Button variant="outline" onclick={handleEditDetails}>
                <Edit class="h-4 w-4 mr-2" />
                Edit Details
            </Button>
            <Button variant="outline" onclick={handleEditImage}>
                <Upload class="h-4 w-4 mr-2" />
                Update Image
            </Button>
            <Button variant="outline" onclick={handleRestockDialog}>
                <Package class="h-4 w-4 mr-2" />
                Restock
            </Button>
            <Button variant="outline" onclick={handlePricingDialog}>
                Update Pricing
            </Button>
            <Button variant="outline">
               Update Metrics
            </Button>
        </div>
    </div>

    <!-- Tabs -->
    <Tabs.Root value="details" class="w-full">
        <Tabs.List class="grid w-full grid-cols-4">
            <Tabs.Trigger value="overview">Overview</Tabs.Trigger>
            <Tabs.Trigger value="details">Details</Tabs.Trigger>
            <Tabs.Trigger value="pricing">Pricing</Tabs.Trigger>
        </Tabs.List>

        <Tabs.Content value="overview" class="mt-6">
            <!-- Product Overview Card -->
            {#if $selectedProduct}
                <Card.Root class="mb-6">
                    <Card.Content class="p-6">
                        <div class="grid grid-cols-1 md:grid-cols-3 gap-6">
                            <div class="aspect-square w-full overflow-hidden rounded-md">
                                {#if $selectedProduct.image_url}
                                    <img 
                                        src={imageUrl}
                                        alt="{$selectedProduct.name}" 
                                        class="w-full aspect-square rounded-md object-cover shadow-sm" 
                                    />
                                {:else}
                                    <div class="w-full aspect-square bg-gray-200 rounded-md flex items-center justify-center">
                                        <span class="text-gray-500">No image available</span>
                                    </div>
                                {/if}
                            
                            </div>
                            <div class="col-span-2 space-y-4">
                                <div class="grid grid-cols-2 gap-4">
                                    <div>
                                        <p class="text-sm text-muted-foreground">Base Price</p>
                                        <p class="text-2xl font-bold">${$selectedProduct.base_price}</p>
                                    </div>
                                    <div>
                                        <p class="text-sm text-muted-foreground">Stock</p>
                                        <p class="text-2xl font-bold">{$selectedProduct.quantity}</p>
                                    </div>
                                    <div>
                                        <p class="text-sm text-muted-foreground">Rating</p>
                                        <p class="text-2xl font-bold">{$selectedProduct.average_rating.toFixed(1)}</p>
                                    </div>
                                    <div>
                                        <p class="text-sm text-muted-foreground">Status</p>
                                        <span class={`px-2 py-1 rounded-full text-sm ${$selectedProduct.is_available ? 'bg-green-100 text-green-800' : 'bg-red-100 text-red-800'}`}>
                                            {$selectedProduct.is_available ? 'Available' : 'Unavailable'}
                                        </span>
                                    </div>
                                </div>
                                <div>
                                    <p class="text-sm text-muted-foreground">Description</p>
                                    <p class="text-sm">{$selectedProduct.description}</p>
                                </div>
                            </div>
                        </div>
                    </Card.Content>
                </Card.Root>
            {/if}
        </Tabs.Content>

        <Tabs.Content value="details" class="mt-6">
            <Card.Root>
                <Card.Header>
                    <Card.Title>Product Details</Card.Title>
                    <Card.Description>Detailed information about this product</Card.Description>
                </Card.Header>
                <Card.Content>
                    {#if $selectedProduct}
                        <div class="space-y-4">
                            <div class="grid grid-cols-2 gap-4">
                                <div>
                                    <Label>Product ID</Label>
                                    <p class="text-sm">{$selectedProduct.id}</p>
                                </div>
                                <div>
                                    <Label>Created At</Label>
                                    <p class="text-sm">{formatDate($selectedProduct.created_at)}</p>
                                </div>
                                <div>
                                    <Label>Last Updated</Label>
                                    <p class="text-sm">{formatDate($selectedProduct.updated_at)}</p>
                                </div>
                                <div>
                                    <Label>Last Restocked</Label>
                                    <p class="text-sm">{formatDate($selectedProduct.last_restocked_at)}</p>
                                </div>
                                <div>
                                    <Label>Total Sales</Label>
                                    <p class="text-sm">{$selectedProduct.total_sales_count}</p>
                                </div>
                                <div>
                                    <Label>Total Revenue</Label>
                                    <p class="text-sm">${$selectedProduct.total_revenue}</p>
                                </div>
                                <div>
                                    <Label>Sales Velocity (30d)</Label>
                                    <p class="text-sm">{$selectedProduct.sales_velocity_30d}</p>
                                </div>
                                <div>
                                    <Label>Category Rank</Label>
                                    <p class="text-sm">#{$selectedProduct.category_rank}</p>
                                </div>
                            </div>
                        </div>
                    {/if}
                </Card.Content>
            </Card.Root>
        </Tabs.Content>

        <Tabs.Content value="pricing" class="mt-6">
            <Card.Root>
                <Card.Header>
                    <Card.Title>Price Recommendations</Card.Title>
                    <Card.Description>AI-generated pricing recommendations based on market data</Card.Description>
                </Card.Header>
                <Card.Content>
                    {#if $priceRecommendations.length > 0}
                        <Table.Root>
                            <Table.Header>
                                <Table.Row>
                                    <Table.Head>Date</Table.Head>
                                    <Table.Head>Median Price</Table.Head>
                                    <Table.Head>Min Price</Table.Head>
                                    <Table.Head>Max Price</Table.Head>
                                    <Table.Head>SERP Results</Table.Head>
                                    <Table.Head>Actions</Table.Head>
                                </Table.Row>
                            </Table.Header>
                            <Table.Body>
                                {#each $priceRecommendations as rec}
                                    <Table.Row class="cursor-pointer hover:bg-muted/50">
                                        <Table.Cell>{formatDate(rec.created_at)}</Table.Cell>
                                        <Table.Cell>${rec.median_price || 'N/A'}</Table.Cell>
                                        <Table.Cell>${rec.min_price || 'N/A'}</Table.Cell>
                                        <Table.Cell>${rec.max_price || 'N/A'}</Table.Cell>
                                        <Table.Cell>
                                            <span class="inline-flex items-center px-2 py-1 rounded-full text-xs bg-blue-100 text-blue-800">
                                                {rec.serp_results?.length || 0} results
                                            </span>
                                        </Table.Cell>
                                        <Table.Cell>
                                            <Button 
                                                variant="ghost" 
                                                size="sm" 
                                                onclick={() => handleViewSerpResults(rec)}
                                                disabled={!rec.serp_results || rec.serp_results.length === 0}
                                            >
                                                <Eye class="h-4 w-4 mr-1" />
                                                View Details
                                            </Button>
                                        </Table.Cell>
                                    </Table.Row>
                                {/each}
                            </Table.Body>
                        </Table.Root>
                    {:else}
                        <div class="text-center py-8">
                            <p class="text-muted-foreground">No price recommendations available</p>
                            <Button class="mt-4" onclick={() => productHelpers.scrapeSERP(productId)}>
                                Generate Recommendations
                            </Button>
                        </div>
                    {/if}
                </Card.Content>
            </Card.Root>
        </Tabs.Content>
    </Tabs.Root>
</div>

<!-- Edit Details Dialog -->
<Dialog.Root bind:open={editDetailsOpen}>
    <Dialog.Content class="max-w-2xl">
        <Dialog.Header>
            <Dialog.Title>Edit Product Information</Dialog.Title>
            <Dialog.Description>Make changes to the product's basic information.</Dialog.Description>
        </Dialog.Header>
        
        <form onsubmit={handleSaveBasicInfo} class="space-y-6">
            <div class="space-y-2">
                <Label for="editName">Product Name</Label>
                <Input 
                    id="editName" 
                    class="w-full" 
                    placeholder="Enter product name" 
                    bind:value={editName} 
                />
            </div>

            <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
                <div class="space-y-2">
                    <Label for="brand">Brand</Label>
                    <Select.Root type="single" value={selectedBrandId?.toString()} onValueChange={(value) => selectedBrandId = Number(value)}>
                        <Select.Trigger class="w-full">
                            {$brands.find((b) => b.id === selectedBrandId)?.name || "Select Brand"}
                        </Select.Trigger>
                        <Select.Content>
                            <Select.Group>
                                <Select.GroupHeading>Brands</Select.GroupHeading>
                                {#each $brands as brand (brand.id)}
                                    <Select.Item value={brand.id.toString()} label={brand.name} />
                                {/each}
                            </Select.Group>
                        </Select.Content>
                    </Select.Root>
                </div>
                <div class="space-y-2">
                    <Label for="category">Category</Label>
                    <Select.Root type="single" value={selectedCategoryId?.toString()} onValueChange={(value) => selectedCategoryId = Number(value)}>
                        <Select.Trigger class="w-full">
                            {$categories.find((c) => c.id === selectedCategoryId)?.name || "Select Category"}
                        </Select.Trigger>
                        <Select.Content>
                            <Select.Group>
                                <Select.GroupHeading>Categories</Select.GroupHeading>
                                {#each $categories as category (category.id)}
                                    <Select.Item value={category.id.toString()} label={category.name} />
                                {/each}
                            </Select.Group>
                        </Select.Content>
                    </Select.Root>
                </div>
            </div>

            <div class="space-y-2">
                <Label for="editDescription">Description</Label>
                <Textarea 
                    id="editDescription" 
                    class="min-h-[100px]" 
                    placeholder="Enter product description" 
                    bind:value={editDescription} 
                />
            </div>

            <div class="flex items-center space-x-2">
                <Switch 
                    id="editIsActive" 
                    checked={editIsActive} 
                    onCheckedChange={(checked) => editIsActive = checked} 
                />
                <Label for="editIsActive">Product {editIsActive ? 'Active' : 'Inactive'}</Label>
            </div>

            <Dialog.Footer>
                <Button type="button" variant="outline" onclick={() => editDetailsOpen = false}>
                    Cancel
                </Button>
                <Button type="submit" disabled={isSaving}>
                    {isSaving ? 'Saving...' : 'Save Changes'}
                </Button>
            </Dialog.Footer>
        </form>
    </Dialog.Content>
</Dialog.Root>

<!-- Update Image Dialog -->
<Dialog.Root bind:open={editImageOpen}>
    <Dialog.Content class="max-w-2xl">
        <Dialog.Header>
            <Dialog.Title>Update Product Image</Dialog.Title>
            <Dialog.Description>Upload a new image for this product.</Dialog.Description>
        </Dialog.Header>
        
        <form onsubmit={handleUpdateImage} class="space-y-6">
            <div class="grid grid-cols-1 md:grid-cols-2 gap-6 items-center">
                <div class="flex flex-col gap-3">
                    <div class="border-2 border-dashed rounded-md p-3">
                        <Label for="image" class="flex flex-col items-center gap-2 cursor-pointer py-4">
                            <Upload class="h-8 w-8 text-muted-foreground" />
                            <span class="text-sm text-muted-foreground">Click to upload</span>
                            <span class="text-sm text-muted-foreground">PNG, JPG, GIF (2MB max)</span>
                            <Input id="image" type="file" accept="image/*" class="hidden" onchange={handleImageChange} />
                        </Label>
                    </div>
                    <p class="text-sm text-gray-500">
                        {imageFile ? `Selected file: ${imageFile.name}` : 
                        image_path ? `Current image: ${image_path}` : 
                        "No image currently set"}
                    </p>
                </div>
                <div class="flex justify-center">
                    {#if imagePreview}
                        <div class="relative w-48 h-48 border rounded-md overflow-hidden bg-gray-50">
                            <img
                                src={imagePreview}
                                alt="Product Preview"
                                class="object-contain w-full h-full"
                            />
                        </div>
                    {:else}
                        <div class="w-48 h-48 border rounded-md flex items-center justify-center bg-gray-50">
                            <span class="text-sm text-muted-foreground">No image preview</span>
                        </div>
                    {/if}
                </div>
            </div>

            <Dialog.Footer>
                <Button type="button" variant="outline" onclick={() => { imageFile = null; imagePreview = null; editImageOpen = false; }}>
                    Cancel
                </Button>
                <Button type="submit" disabled={isUpdatingImage}>
                    {isUpdatingImage ? 'Uploading...' : 'Update Image'}
                </Button>
            </Dialog.Footer>
        </form>
    </Dialog.Content>
</Dialog.Root>

<!-- Restock Dialog -->
<Dialog.Root bind:open={restockOpen}>
    <Dialog.Content>
        <Dialog.Header>
            <Dialog.Title>Manage Inventory</Dialog.Title>
            <Dialog.Description>Update inventory levels and configure stock thresholds.</Dialog.Description>
        </Dialog.Header>
        
        <form onsubmit={handleRestock} class="space-y-6">
            <div class="space-y-2">
                <Label for="restockQuantity">Restock Quantity</Label>
                <Input
                    id="restockQuantity"
                    type="number"
                    class="w-full"
                    placeholder="Enter quantity to add"
                    bind:value={restockQuantity}
                    min="1"
                />
                <p class="text-xs text-gray-500">Current stock: {stock_quantity}</p>
            </div>

            <Dialog.Footer>
                <Button type="button" variant="outline" onclick={() => { restockQuantity = 0; restockOpen = false; }}>
                    Cancel
                </Button>
                <Button type="submit" disabled={isRestocking}>
                    {isRestocking ? "Adding..." : "Add Stock"}
                </Button>
            </Dialog.Footer>
        </form>
    </Dialog.Content>
</Dialog.Root>

<!-- Pricing Dialog -->
<Dialog.Root bind:open={pricingOpen}>
    <Dialog.Content>
        <Dialog.Header>
            <Dialog.Title>Update Pricing</Dialog.Title>
            <Dialog.Description>Set new pricing for this product.</Dialog.Description>
        </Dialog.Header>
        
        <form onsubmit={handleUpdatePricing} class="space-y-6">
            <div class="grid grid-cols-2 gap-4">
                <div class="space-y-2">
                    <Label for="basePrice">Base Price</Label>
                    <Input
                        id="basePrice"
                        type="number"
                        step="0.01"
                        bind:value={newBasePrice}
                    />
                </div>
                <div class="space-y-2">
                    <Label for="recommendedPrice">Recommended Price</Label>
                    <Input
                        id="recommendedPrice"
                        type="number"
                        step="0.01"
                        bind:value={newRecommendedPrice}
                    />
                </div>
                <div class="space-y-2">
                    <Label for="minPrice">Minimum Price</Label>
                    <Input
                        id="minPrice"
                        type="number"
                        step="0.01"
                        bind:value={newMinPrice}
                    />
                </div>
                <div class="space-y-2">
                    <Label for="maxPrice">Maximum Price</Label>
                    <Input
                        id="maxPrice"
                        type="number"
                        step="0.01"
                        bind:value={newMaxPrice}
                    />
                </div>
            </div>

            <Dialog.Footer>
                <Button type="button" variant="outline" onclick={() => pricingOpen = false}>
                    Cancel
                </Button>
                <Button type="submit" disabled={isUpdatingPricing}>
                    {isUpdatingPricing ? "Updating..." : "Update Pricing"}
                </Button>
            </Dialog.Footer>
        </form>
    </Dialog.Content>
</Dialog.Root>

<Dialog.Root bind:open={serpResultsOpen}>
    <Dialog.Content class="max-w-[95vw] w-full">
        <Dialog.Header>
            <Dialog.Title>SERP Results for Price Recommendation</Dialog.Title>
            <Dialog.Description>
                Details of search engine results used for the selected price recommendation
            </Dialog.Description>
        </Dialog.Header>
        {#if selectedPriceRecommendation?.serp_results && selectedPriceRecommendation.serp_results.length > 0}
            <div class="w-full overflow-x-auto">
                <Table.Root class="w-full min-w-full">
                    <Table.Header>
                        <Table.Row>
                            <Table.Head class="whitespace-nowrap">Title</Table.Head>
                            <Table.Head class="whitespace-nowrap">Snippet</Table.Head>
                            <Table.Head class="whitespace-nowrap">Link</Table.Head>
                            <Table.Head class="whitespace-nowrap">Source</Table.Head>
                            <Table.Head class="whitespace-nowrap">Extracted Price</Table.Head>
                            <Table.Head class="whitespace-nowrap">Price Confidence</Table.Head>
                            <Table.Head class="whitespace-nowrap">Search Query</Table.Head>
                            <Table.Head class="whitespace-nowrap">Scraped At</Table.Head>
                        </Table.Row>
                    </Table.Header>
                    <Table.Body>
                        {#each selectedPriceRecommendation.serp_results as result}
                            <Table.Row>
                                <Table.Cell class="max-w-xs truncate" title={result.title ?? 'N/A'}>
                                    {result.title ?? 'N/A'}
                                </Table.Cell>
                                <Table.Cell class="max-w-sm truncate" title={result.snippet ?? 'N/A'}>
                                    {result.snippet ?? 'N/A'}
                                </Table.Cell>
                                <Table.Cell class="max-w-xs">
                                    {#if result.link}
                                        <a href={result.link} target="_blank" rel="noopener noreferrer" 
                                           class="text-blue-600 hover:underline truncate block" 
                                           title={result.link}>
                                            {result.link}
                                        </a>
                                    {:else}
                                        N/A
                                    {/if}
                                </Table.Cell>
                                <Table.Cell class="whitespace-nowrap">{result.source ?? 'N/A'}</Table.Cell>
                                <Table.Cell class="whitespace-nowrap">${result.extracted_price ?? 'N/A'}</Table.Cell>
                                <Table.Cell class="whitespace-nowrap">{result.price_confidence ? `${(result.price_confidence * 100).toFixed(1)}%` : 'N/A'}</Table.Cell>
                                <Table.Cell class="max-w-xs truncate" title={result.search_query ?? 'N/A'}>
                                    {result.search_query ?? 'N/A'}
                                </Table.Cell>
                                <Table.Cell class="whitespace-nowrap">{formatDate(result.scraped_at)}</Table.Cell>
                            </Table.Row>
                        {/each}
                    </Table.Body>
                </Table.Root>
            </div>
        {:else}
            <div class="text-center py-4">
                <p class="text-muted-foreground">No SERP results available for this recommendation</p>
            </div>
        {/if}
        <Dialog.Footer>
            <Button variant="outline" onclick={() => serpResultsOpen = false}>Close</Button>
        </Dialog.Footer>
    </Dialog.Content>
</Dialog.Root>