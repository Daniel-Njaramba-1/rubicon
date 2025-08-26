<script lang="ts">
    import { onMount } from "svelte";
    import { goto } from "$app/navigation";

    import * as Dialog from "$lib/components/ui/dialog/index";
    import * as Card from "$lib/components/ui/card/index";
    import * as Select from "$lib/components/ui/select/index";
    import * as Pagination from "$lib/components/ui/pagination/index";
    
    import { Button } from "$lib/components/ui/button/index";
    import { Input } from "$lib/components/ui/input/index";
    import { Label } from "$lib/components/ui/label/index";

    import { Search, Plus, Upload, Eye, ChevronLeft, ChevronRight } from "lucide-svelte";
    import { MediaQuery } from "svelte/reactivity";

    import { productCards, productHelpers, isLoading, error, type CreateProductRequest, type ProductCard } from "$lib/stores/product";
    import { brands, brandHelpers, type Brand } from "$lib/stores/brand";
    import { categories, categoryHelpers, type Category } from "$lib/stores/category";

    // Pagination and filtering state
    let currentPage = $state<number>(1);
    let totalCount = $state<number>(0);
    let perPage = $state<number>(12); // Products per page
    let searchQuery = $state<string>("");
    let selectedBrandFilter = $state<string>("");
    let selectedCategoryFilter = $state<string>("");
    
    // Dialog and form state
    let createDialogOpen = $state<boolean>(false);
    let selectedProductLocal = $state<ProductCard | null>(null);  
    let isCreating = $state<boolean>(false);
    
    // Form fields with consistent naming
    let newProductName = $state<string>("");
    let selectedBrandId = $state<number>(0);
    let selectedCategoryId = $state<number>(0);
    let newProductDescription = $state<string>("");
    let newProductInitialStock = $state<number>(0);
    let imageFile: File | null = $state<File | null>(null);
    let imagePreview: string | null = $state<string | null>(null);
    let newProductLoading = $state<boolean>(false);

    // Media query for responsive pagination
    const isDesktop = new MediaQuery("(min-width: 768px)");
    const paginationSiblingCount = $derived(isDesktop.current ? 1 : 0);

    // Debounced search to avoid too many API calls
    let searchTimeout: ReturnType<typeof setTimeout>;
    
    $effect(() => {
        clearTimeout(searchTimeout);
        searchTimeout = setTimeout(() => {
            currentPage = 1; // Reset to first page when search changes
            fetchProducts();
        }, 300);
    })

    onMount(async () => {
        await fetchProducts();
        await handleFetchBrands();
        await handleFetchCategories();
    });

    async function fetchProducts() {
        const filters = {
            search: searchQuery || undefined,
            brand: selectedBrandFilter || undefined,
            category: selectedCategoryFilter || undefined
        };

        const response = await productHelpers.fetchProductCards(currentPage, filters);
        if (response.success && response.data) {
            totalCount = response.data.total || 0;
        } else if (!response.success) {
            console.error("Failed to fetch products: ", response.error);
        }
    }

    function handleCreateProduct() {
        // Reset form fields
        newProductName = "";
        selectedBrandId = 0;
        selectedCategoryId = 0;
        newProductDescription = "";
        newProductInitialStock = 0;
        imageFile = null;
        imagePreview = null;
        createDialogOpen = true;
    }

    async function handleFetchCategories() {
        const response = await categoryHelpers.fetchCategories();
        if (!response.success) {
            console.error("Failed to fetch categories:", response.error);
        }
    }

    async function handleFetchBrands() {
        const response = await brandHelpers.fetchBrands();
        if (!response.success) {
            console.error("Failed to fetch brands:", response.error);
        }
    }

    // Handle pagination page change
    function handlePageChange(page: number) {
        currentPage = page;
        fetchProducts();
    }

    // Handle filter changes
    function handleBrandFilterChange(value: string | undefined) {
        selectedBrandFilter = value || "";
        currentPage = 1;
        fetchProducts();
    }

    function handleCategoryFilterChange(value: string | undefined) {
        selectedCategoryFilter = value || "";
        currentPage = 1;
        fetchProducts();
    }

    function clearFilters() {
        searchQuery = "";
        selectedBrandFilter = "";
        selectedCategoryFilter = "";
        currentPage = 1;
        fetchProducts();
    }

    // Brand and category trigger content for create form
    let brandTriggerContent = $derived($brands.find((f) => f.id === selectedBrandId)?.name ?? "Select Brand");
    let categoryTriggerContent = $derived($categories.find((f) => f.id === selectedCategoryId)?.name ?? "Select Category");
    
    // Filter trigger content
    let brandFilterTriggerContent = $derived(
        selectedBrandFilter ? $brands.find((b) => b.name === selectedBrandFilter)?.name ?? "All Brands" : "All Brands"
    );
    let categoryFilterTriggerContent = $derived(
        selectedCategoryFilter ? $categories.find((c) => c.name === selectedCategoryFilter)?.name ?? "All Categories" : "All Categories"
    );

    // Handle image selection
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

    async function handleSubmitNewProduct(event: Event) {
        event.preventDefault();
        
        // Validation
        if (!newProductName.trim()) {
            alert("Product name is required");
            return;
        }
        
        if (selectedBrandId === 0) {
            alert("Please select a brand");
            return;
        }
        
        if (selectedCategoryId === 0) {
            alert("Please select a category");
            return;
        }
        
        if (!imageFile) {
            alert("Product image is required");
            return;
        }
        
        if (newProductInitialStock < 0) {
            alert("Initial stock cannot be negative");
            return;
        }

        newProductLoading = true;

        try {
            const createProductData: CreateProductRequest = {
                name: newProductName,
                brand_id: selectedBrandId,
                category_id: selectedCategoryId,
                description: newProductDescription,
                image: imageFile,
                quantity: newProductInitialStock
            };

            const response = await productHelpers.createProduct(createProductData);
            
            if (response.success) {
                createDialogOpen = false;
                // Reset form
                handleCreateProduct();
                alert("Product created successfully!");
                // Refresh the current page
                await fetchProducts();
            } else {
                alert(`Failed to create product: ${response.error}`);
            }
        } catch (err) {
            console.error("Error creating product:", err);
            alert("An error occurred while creating the product");
        } finally {
            newProductLoading = false;
        }
    }

    function handleCancelCreate() {
        createDialogOpen = false;
        // Reset form
        handleCreateProduct();
    }

    function handleViewProduct(product: ProductCard) {
        goto(`/products/${product.product_id}`);
    }
</script>

<div class="container mx-auto py-8 px-4">
    <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4 mb-6">
        <h2 class="text-2xl font-bold">Products</h2>
        
        <div class="flex items-center gap-3">
            <Button onclick={handleCreateProduct}>
                <Plus class="w-4 h-4 mr-2" />
                Add Product
            </Button>
        </div>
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
                <Select.Root type="single" onValueChange={handleBrandFilterChange}>
                    <Select.Trigger class="w-[180px]">{brandFilterTriggerContent}</Select.Trigger>
                    <Select.Content>
                        <Select.Group>
                            <Select.Item value="" label="All Brands" />
                            {#each $brands as brand (brand.id)}
                                <Select.Item value={brand.name} label={brand.name} />
                            {/each}
                        </Select.Group>
                    </Select.Content>
                </Select.Root>
                
                <Select.Root type="single" onValueChange={handleCategoryFilterChange}>
                    <Select.Trigger class="w-[180px]">{categoryFilterTriggerContent}</Select.Trigger>
                    <Select.Content>
                        <Select.Group>
                            <Select.Item value="" label="All Categories" />
                            {#each $categories as category (category.id)}
                                <Select.Item value={category.name} label={category.name} />
                            {/each}
                        </Select.Group>
                    </Select.Content>
                </Select.Root>
                
                <Button variant="outline" onclick={clearFilters}>
                    Clear
                </Button>
            </div>
        </div>
        
        {#if searchQuery || selectedBrandFilter || selectedCategoryFilter}
            <div class="text-sm text-gray-600">
                Showing {$productCards.length} of {totalCount} products
                {#if searchQuery}for "{searchQuery}"{/if}
                {#if selectedBrandFilter}in {selectedBrandFilter}{/if}
                {#if selectedCategoryFilter}under {selectedCategoryFilter}{/if}
            </div>
        {/if}
    </div>
    
    {#if $isLoading && $productCards.length === 0}
        <div class="flex justify-center items-center h-48">
            <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-gray-900"></div>
        </div>
    {:else if $error}
        <div class="border border-red-300 bg-red-50 p-4 rounded-lg text-red-800">
            Error: {$error}
        </div>
    {:else if !$productCards || $productCards.length === 0}
        <div class="text-center py-12">
            <div class="text-gray-500 text-lg mb-4">
                {searchQuery || selectedBrandFilter || selectedCategoryFilter ? 'No products found matching your criteria' : 'No products found'}
            </div>
            <div class="space-y-2">
                {#if searchQuery || selectedBrandFilter || selectedCategoryFilter}
                    <Button variant="outline" onclick={clearFilters}>
                        Clear filters
                    </Button>
                {/if}
                <Button onclick={handleCreateProduct}>
                    <Plus class="w-4 h-4 mr-2" />
                    Add your first product
                </Button>
            </div>
        </div>
    {:else}        
        <div class="bg-white shadow-md rounded-lg overflow-hidden">
            <div class="grid grid-cols-1 sm:grid-cols-2 md:grid-cols-3 lg:grid-cols-4 gap-6 p-6">
                {#each $productCards as product (product.product_id)}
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
                                <span class={product.quantity <= 10 ? 'text-red-600 font-medium text-xs' : 'text-xs'}>
                                    Stock: {product.quantity}
                                </span>
                            </div>
                            <div class="mt-2 flex items-center gap-2 text-sm">
                                <span class="text-yellow-500">★</span>
                                <span>{product.average_rating.toFixed(1)}</span>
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

<!-- Create Product Dialog -->
<Dialog.Root bind:open={createDialogOpen}>
    <Dialog.Content class="max-w-4xl max-h-[90vh] overflow-y-auto">
        <Dialog.Header>
            <Dialog.Title>Create New Product</Dialog.Title>
        </Dialog.Header>
        
        <form onsubmit={handleSubmitNewProduct} class="space-y-6">
            <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
                <div class="space-y-2">
                    <Label for="brand">Brand *</Label>
                    <Select.Root type="single" onValueChange={(value) => selectedBrandId = Number(value)}>
                        <Select.Trigger>{brandTriggerContent}</Select.Trigger>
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
                    <Label for="category">Category *</Label>
                    <Select.Root type="single" onValueChange={(value) => selectedCategoryId = Number(value)}>
                        <Select.Trigger>{categoryTriggerContent}</Select.Trigger>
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
                <Label for="name">Product Name *</Label>
                <Input 
                    id="name" 
                    bind:value={newProductName}
                    placeholder="Enter product name"
                    required
                />
            </div>

            <div class="space-y-2">
                <Label for="description">Description</Label>
                <Input 
                    id="description" 
                    bind:value={newProductDescription}
                    placeholder="Enter product description"
                />
            </div>

            <div class="space-y-2">
                <Label for="initialStock">Initial Stock</Label>
                <Input 
                    id="initialStock" 
                    type="number"
                    min="0"
                    bind:value={newProductInitialStock}
                    placeholder="0"
                />
            </div>

            <div class="space-y-4">
                <Label for="image">Product Image *</Label>
                <div class="grid grid-cols-1 md:grid-cols-2 gap-4 items-center">
                    <div class="flex flex-col gap-2">
                        <div class="border-2 border-dashed rounded-md p-4">
                            <Label for="image" class="flex flex-col items-center gap-2 cursor-pointer py-4">
                                <Upload class="h-8 w-8 text-muted-foreground" />
                                <span class="text-sm text-muted-foreground">Click to upload</span>
                                <span class="text-xs text-muted-foreground">PNG, JPG, GIF (2MB max)</span>
                                <Input 
                                    id="image" 
                                    type="file" 
                                    accept="image/*" 
                                    class="hidden" 
                                    onchange={handleImageChange}
                                    required
                                />
                            </Label>
                        </div>
                    </div>
                    <div class="flex justify-center">
                        {#if imagePreview}
                            <div class="relative w-40 h-40 border rounded-md overflow-hidden">
                                <img
                                    src={imagePreview}
                                    alt="Product Preview"
                                    class="object-cover w-full h-full"
                                />
                            </div>
                        {:else}
                            <div class="w-40 h-40 border rounded-md flex items-center justify-center bg-muted">
                                <span class="text-sm text-muted-foreground">No image</span>
                            </div>
                        {/if}
                    </div>
                </div>
            </div>

            <Dialog.Footer class="flex justify-end gap-2">
                <Button type="button" variant="outline" onclick={handleCancelCreate}>
                    Cancel
                </Button>
                <Button type="submit" disabled={newProductLoading}>
                    {newProductLoading ? 'Creating...' : 'Create Product'}
                </Button>
            </Dialog.Footer>
        </form>
    </Dialog.Content>
</Dialog.Root>