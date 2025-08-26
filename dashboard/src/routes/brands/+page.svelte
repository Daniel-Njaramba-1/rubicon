<script lang="ts">
    import { onMount } from "svelte";
    
    import * as Table from "$lib/components/ui/table/index";
    import * as Dialog from "$lib/components/ui/dialog/index";
    import { Button } from "$lib/components/ui/button/index";
    import { Input } from "$lib/components/ui/input/index";
    import { Label } from "$lib/components/ui/label/index";
    import { Search, Edit, Trash2, Plus } from "lucide-svelte";
    import { brands, isLoading, error, brandHelpers } from "$lib/stores/brand";
    import type { Brand } from "$lib/stores/brand";
    import { goto } from "$app/navigation";
  
    // Local state
    let searchQuery = $state<string>("");
    let editDialogOpen = $state<boolean>(false);
    let deleteDialogOpen = $state<boolean>(false);
    let createDialogOpen = $state<boolean>(false);
    let selectedBrand = $state<Brand | null>(null);
    let editingName = $state<string>("");
    let creatingName = $state<string>("");
    let isUpdating = $state<boolean>(false);
    let isDeleting = $state<boolean>(false);
    let isCreating = $state<boolean>(false);
    
    // Computed filtered brands
    let filteredBrands = $derived(
        $brands.filter(brand => 
            brand.name.toLowerCase().includes(searchQuery.toLowerCase())
        )
    );
    
    // Fetch brands on component mount
    onMount(async () => {
        const response = await brandHelpers.fetchBrands();
        if (!response.success) {
            console.error("Failed to fetch brands:", response.error);
        }
    });

    const handleCreateBrand = () => {
        creatingName = "";
        createDialogOpen = true;
    };

    const handleSaveCreate = async () => {
        if (!creatingName.trim()) return;
        
        isCreating = true;
        const response = await brandHelpers.createBrand(creatingName.trim());
        
        if (response.success) {
            // Update the local store
            await brandHelpers.fetchBrands();
            createDialogOpen = false;
            creatingName = "";
        } else {
            // Handle error - you might want to show a toast notification
            console.error("Failed to create brand:", response.error);
        }
        isCreating = false;
    };

    // Handle edit brand
    const handleEditBrand = (brand: Brand) => {
        selectedBrand = brand;
        editingName = brand.name;
        editDialogOpen = true;
    };

    // Handle save edit
    const handleSaveEdit = async () => {
        if (!selectedBrand || !editingName.trim()) return;
        
        isUpdating = true;
        const response = await brandHelpers.updateBrand(selectedBrand.id, editingName.trim());
        
        if (response.success) {
            // Update the local store
            await brandHelpers.fetchBrands();
            editDialogOpen = false;
            selectedBrand = null;
            editingName = "";
        } else {
            // Handle error - you might want to show a toast notification
            console.error("Failed to update brand:", response.error);
        }
        isUpdating = false;
    };

    // Handle delete confirmation
    const handleDeleteConfirm = (brand: Brand) => {
        selectedBrand = brand;
        deleteDialogOpen = true;
    };

    // Handle delete brand
    const handleDeleteBrand = async () => {
        if (!selectedBrand) return;
        
        isDeleting = true;
        const response = await brandHelpers.deleteBrand(selectedBrand.id);
        
        if (response.success) {
            // Update the local store
            await brandHelpers.fetchBrands();
            deleteDialogOpen = false;
            selectedBrand = null;
        } else {
            // Handle error
            console.error("Failed to delete brand:", response.error);
        }
        isDeleting = false;
    };

    // Handle row click (navigate to brand detail)
    const handleRowClick = (brand: Brand, event: MouseEvent) => {
        // Don't navigate if clicking on action buttons
        const target = event.target as HTMLElement;
        if (target.closest('button')) return;
        
        goto(`/brands/${brand.id}`, { state: { brand } });
    };
</script>

<div class="container mx-auto py-8 px-4">
    <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4 mb-6">
        <h2 class="text-2xl font-bold">Brands</h2>
        
        <div class="flex items-center gap-3">
            <div class="relative w-full sm:w-[400px]">
                <Search class="absolute left-3 top-3 h-4 w-4 text-gray-500" />
                <Input
                    id="search"
                    type="search"
                    placeholder="Search brands..."
                    class="pl-10"
                    bind:value={searchQuery}
                />
            </div>
            
            <Button onclick={handleCreateBrand}>
                <Plus class="w-4 h-4 mr-2" />
                Create Brand
            </Button>
        </div>
    </div>
    
    {#if $isLoading && $brands.length === 0}
        <div class="flex justify-center items-center h-48">
            <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-gray-900"></div>
        </div>
    {:else if $error}
        <div class="border border-red-300 bg-red-50 p-4 rounded-lg text-red-800">
            Error: {$error}
        </div>
    {:else if !$brands || $brands.length === 0}
        <div class="text-center py-12">
            <div class="text-gray-500 text-lg mb-4">No brands found</div>
            <Button onclick={handleCreateBrand}>
                <Plus class="w-4 h-4 mr-2" />
                Create your first brand
            </Button>
        </div>
    {:else}        
        <div class="bg-white shadow-md rounded-lg overflow-hidden">
            <Table.Root>
                <Table.Header>
                    <Table.Row>
                        <Table.Head class="w-20">ID</Table.Head>
                        <Table.Head>Name</Table.Head>
                        <Table.Head class="w-32 text-right">Actions</Table.Head>
                    </Table.Row>
                </Table.Header>
                <Table.Body>
                    {#each filteredBrands as brand (brand.id)}
                    <Table.Row 
                        class="hover:bg-gray-50 cursor-pointer" 
                        onclick={(event) => handleRowClick(brand, event)}
                    >
                        <Table.Cell class="font-medium">
                            {brand.id}
                        </Table.Cell>
                        <Table.Cell class="font-medium">
                            {brand.name}
                        </Table.Cell>
                        <Table.Cell class="text-right">
                            <div class="flex items-center justify-end gap-2">
                                <Button
                                    variant="ghost"
                                    size="sm"
                                    onclick={(e) => {
                                        e.stopPropagation();
                                        handleEditBrand(brand);
                                    }}
                                    class="h-8 w-8 p-0"
                                >
                                    <Edit class="h-4 w-4" />
                                </Button>
                                <Button
                                    variant="ghost"
                                    size="sm"
                                    onclick={(e) => {
                                        e.stopPropagation();
                                        handleDeleteConfirm(brand);
                                    }}
                                    class="h-8 w-8 p-0 text-red-600 hover:text-red-700 hover:bg-red-50"
                                >
                                    <Trash2 class="h-4 w-4" />
                                </Button>
                            </div>
                        </Table.Cell>
                    </Table.Row>
                    {/each}
                </Table.Body>
            </Table.Root>
        </div>
        
        {#if filteredBrands.length === 0 && searchQuery}
            <div class="text-center py-8 text-gray-500">
                No brands found matching "{searchQuery}"
            </div>
        {/if}
    {/if}
</div>

<!-- Create Brand Dialog -->
<Dialog.Root bind:open={createDialogOpen}>
    <Dialog.Content class="sm:max-w-[425px]">
        <Dialog.Header>
            <Dialog.Title>Create Brand</Dialog.Title>
            <Dialog.Description>
                Create a new brand. Click save when you're done.
            </Dialog.Description>
        </Dialog.Header>
        <div class="grid gap-4 py-4">
            <div class="grid grid-cols-4 items-center gap-4">
                <Label for="brandName" class="text-right">Name</Label>
                <Input 
                    id="brandName" 
                    bind:value={creatingName}
                    class="col-span-3" 
                    placeholder="Enter brand name"
                    disabled={isCreating}
                />
            </div>
        </div>
        <Dialog.Footer>
            <Button 
                variant="outline" 
                onclick={() => {
                    createDialogOpen = false;
                    creatingName = "";
                }}
                disabled={isCreating}
            >
                Cancel
            </Button>
            <Button 
                onclick={handleSaveCreate}
                disabled={isCreating || !creatingName.trim()}
            >
                {#if isCreating}
                    <div class="animate-spin rounded-full h-4 w-4 border-b-2 border-white mr-2"></div>
                {/if}
                Create Brand
            </Button>
        </Dialog.Footer>
    </Dialog.Content>
</Dialog.Root>

<!-- Edit Brand Dialog -->
<Dialog.Root bind:open={editDialogOpen}>
    <Dialog.Content class="sm:max-w-[425px]">
        <Dialog.Header>
            <Dialog.Title>Edit Brand</Dialog.Title>
            <Dialog.Description>
                Make changes to the brand name. Click save when you're done.
            </Dialog.Description>
        </Dialog.Header>
        <div class="grid gap-4 py-4">
            <div class="grid grid-cols-4 items-center gap-4">
                <Label for="brandName" class="text-right">Name</Label>
                <Input 
                    id="brandName" 
                    bind:value={editingName}
                    class="col-span-3" 
                    placeholder="Enter brand name"
                    disabled={isUpdating}
                />
            </div>
        </div>
        <Dialog.Footer>
            <Button 
                variant="outline" 
                onclick={() => {
                    editDialogOpen = false;
                    selectedBrand = null;
                    editingName = "";
                }}
                disabled={isUpdating}
            >
                Cancel
            </Button>
            <Button 
                onclick={handleSaveEdit}
                disabled={isUpdating || !editingName.trim()}
            >
                {#if isUpdating}
                    <div class="animate-spin rounded-full h-4 w-4 border-b-2 border-white mr-2"></div>
                {/if}
                Save Changes
            </Button>
        </Dialog.Footer>
    </Dialog.Content>
</Dialog.Root>

<!-- Delete Confirmation Dialog -->
<Dialog.Root bind:open={deleteDialogOpen}>
    <Dialog.Content class="sm:max-w-[425px]">
        <Dialog.Header>
            <Dialog.Title>Delete Brand</Dialog.Title>
            <Dialog.Description>
                Are you sure you want to delete "{selectedBrand?.name}"? This action cannot be undone.
            </Dialog.Description>
        </Dialog.Header>
        <Dialog.Footer>
            <Button 
                variant="outline" 
                onclick={() => {
                    deleteDialogOpen = false;
                    selectedBrand = null;
                }}
                disabled={isDeleting}
            >
                Cancel
            </Button>
            <Button 
                variant="destructive"
                onclick={handleDeleteBrand}
                disabled={isDeleting}
            >
                {#if isDeleting}
                    <div class="animate-spin rounded-full h-4 w-4 border-b-2 border-white mr-2"></div>
                {/if}
                Delete Brand
            </Button>
        </Dialog.Footer>
    </Dialog.Content>
</Dialog.Root>