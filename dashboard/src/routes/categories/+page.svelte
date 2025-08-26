<script lang="ts">
    import { onMount } from "svelte";
    import { Button } from "$lib/components/ui/button/index";
    import * as Table from "$lib/components/ui/table/index";
    import * as Dialog from "$lib/components/ui/dialog/index";
    import { Input } from "$lib/components/ui/input/index";
    import { Label } from "$lib/components/ui/label/index";
    import { Search, Edit, Trash2, Plus } from "lucide-svelte";
    import { categories, isLoading, error, categoryHelpers } from "$lib/stores/category";
    import type { Category } from "$lib/stores/category";
    import { goto } from "$app/navigation";
  
    // Local state
    let searchQuery = $state<string>("");
    let editDialogOpen = $state<boolean>(false);
    let deleteDialogOpen = $state<boolean>(false);
    let createDialogOpen = $state<boolean>(false);
    let selectedCategory = $state<Category | null>(null);
    let editingName = $state<string>("");
    let creatingName = $state<string>("");
    let isUpdating = $state<boolean>(false);
    let isDeleting = $state<boolean>(false);
    let isCreating = $state<boolean>(false);
    
    // Computed filtered categories
    let filteredCategories = $derived(
        $categories.filter(category => 
            category.name.toLowerCase().includes(searchQuery.toLowerCase())
        )
    );
    
    // Fetch categories on component mount
    onMount(async () => {
        const response = await categoryHelpers.fetchCategories();
        if (!response.success) {
            console.error("Failed to fetch categories:", response.error);
        }
    });

    const handleCreateCategory = () => {
        creatingName = "";
        createDialogOpen = true;
    };

    // Handle save create
    const handleSaveCreate = async () => {
        if (!creatingName.trim()) return;
        
        isCreating = true;
        const response = await categoryHelpers.createCategory(creatingName.trim());
        
        if (response.success) {
            // Update the local store
            await categoryHelpers.fetchCategories();
            createDialogOpen = false;
            creatingName = "";
        } else {
            // Handle error - you might want to show a toast notification
            console.error("Failed to create category:", response.error);
        }
        isCreating = false;
    };

    // Handle edit category
    const handleEditCategory = (category: Category) => {
        selectedCategory = category;
        editingName = category.name;
        editDialogOpen = true;
    };

    // Handle save edit
    const handleSaveEdit = async () => {
        if (!selectedCategory || !editingName.trim()) return;
        
        isUpdating = true;
        const response = await categoryHelpers.updateCategory(selectedCategory.id, editingName.trim());
        
        if (response.success) {
            // Update the local store
            await categoryHelpers.fetchCategories();
            editDialogOpen = false;
            selectedCategory = null;
            editingName = "";
        } else {
            // Handle error - you might want to show a toast notification
            console.error("Failed to update category:", response.error);
        }
        isUpdating = false;
    };

    // Handle delete confirmation
    const handleDeleteConfirm = (category: Category) => {
        selectedCategory = category;
        deleteDialogOpen = true;
    };

    // Handle delete category
    const handleDeleteCategory = async () => {
        if (!selectedCategory) return;
        
        isDeleting = true;
        const response = await categoryHelpers.deleteCategory(selectedCategory.id);
        
        if (response.success) {
            // Update the local store
            await categoryHelpers.fetchCategories();
            deleteDialogOpen = false;
            selectedCategory = null;
        } else {
            // Handle error
            console.error("Failed to delete category:", response.error);
        }
        isDeleting = false;
    };

    // Handle row click (navigate to category detail)
    const handleRowClick = (category: Category, event: MouseEvent) => {
        // Don't navigate if clicking on action buttons
        const target = event.target as HTMLElement;
        if (target.closest('button')) return;
        
        goto(`/categories/${category.id}`, { state: { category } });
    };
</script>

<div class="container mx-auto py-8 px-4">
    <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4 mb-6">
        <h2 class="text-2xl font-bold">Categories</h2>
        
        <div class="flex items-center gap-3">
            <div class="relative w-full sm:w-[400px]">
                <Search class="absolute left-3 top-3 h-4 w-4 text-gray-500" />
                <Input
                    id="search"
                    type="search"
                    placeholder="Search categories..."
                    class="pl-10"
                    bind:value={searchQuery}
                />
            </div>
            
            <Button onclick={handleCreateCategory}>
                <Plus class="w-4 h-4 mr-2" />
                Create Category
            </Button>
        </div>
    </div>
    
    {#if $isLoading && $categories.length === 0}
        <div class="flex justify-center items-center h-48">
            <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-gray-900"></div>
        </div>
    {:else if $error}
        <div class="border border-red-300 bg-red-50 p-4 rounded-lg text-red-800">
            Error: {$error}
        </div>
    {:else if !$categories || $categories.length === 0}
        <div class="text-center py-12">
            <div class="text-gray-500 text-lg mb-4">No categories found</div>
            <Button onclick={handleCreateCategory}>
                <Plus class="w-4 h-4 mr-2" />
                Create your first category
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
                    {#each filteredCategories as category (category.id)}
                    <Table.Row 
                        class="hover:bg-gray-50 cursor-pointer" 
                        onclick={(event) => handleRowClick(category, event)}
                    >
                        <Table.Cell class="font-medium">
                            {category.id}
                        </Table.Cell>
                        <Table.Cell class="font-medium">
                            {category.name}
                        </Table.Cell>
                        <Table.Cell class="text-right">
                            <div class="flex items-center justify-end gap-2">
                                <Button
                                    variant="ghost"
                                    size="sm"
                                    onclick={(e) => {
                                        e.stopPropagation();
                                        handleEditCategory(category);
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
                                        handleDeleteConfirm(category);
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
        
        {#if filteredCategories.length === 0 && searchQuery}
            <div class="text-center py-8 text-gray-500">
                No categories found matching "{searchQuery}"
            </div>
        {/if}
    {/if}
</div>

<!-- Create Category Dialog -->
<Dialog.Root bind:open={createDialogOpen}>
    <Dialog.Content class="sm:max-w-[425px]">
        <Dialog.Header>
            <Dialog.Title>Create Category</Dialog.Title>
            <Dialog.Description>
                Create a new category. Click save when you're done.
            </Dialog.Description>
        </Dialog.Header>
        <div class="grid gap-4 py-4">
            <div class="grid grid-cols-4 items-center gap-4">
                <Label for="categoryName" class="text-right">Name</Label>
                <Input 
                    id="categoryName" 
                    bind:value={creatingName}
                    class="col-span-3" 
                    placeholder="Enter category name"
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
                Create Category
            </Button>
        </Dialog.Footer>
    </Dialog.Content>
</Dialog.Root>

<!-- Edit Category Dialog -->
<Dialog.Root bind:open={editDialogOpen}>
    <Dialog.Content class="sm:max-w-[425px]">
        <Dialog.Header>
            <Dialog.Title>Edit Category</Dialog.Title>
            <Dialog.Description>
                Make changes to the category name. Click save when you're done.
            </Dialog.Description>
        </Dialog.Header>
        <div class="grid gap-4 py-4">
            <div class="grid grid-cols-4 items-center gap-4">
                <Label for="categoryName" class="text-right">Name</Label>
                <Input 
                    id="categoryName" 
                    bind:value={editingName}
                    class="col-span-3" 
                    placeholder="Enter category name"
                    disabled={isUpdating}
                />
            </div>
        </div>
        <Dialog.Footer>
            <Button 
                variant="outline" 
                onclick={() => {
                    editDialogOpen = false;
                    selectedCategory = null;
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
            <Dialog.Title>Delete Category</Dialog.Title>
            <Dialog.Description>
                Are you sure you want to delete "{selectedCategory?.name}"? This action cannot be undone.
            </Dialog.Description>
        </Dialog.Header>
        <Dialog.Footer>
            <Button 
                variant="outline" 
                onclick={() => {
                    deleteDialogOpen = false;
                    selectedCategory = null;
                }}
                disabled={isDeleting}
            >
                Cancel
            </Button>
            <Button 
                variant="destructive"
                onclick={handleDeleteCategory}
                disabled={isDeleting}
            >
                {#if isDeleting}
                    <div class="animate-spin rounded-full h-4 w-4 border-b-2 border-white mr-2"></div>
                {/if}
                Delete Category
            </Button>
        </Dialog.Footer>
    </Dialog.Content>
</Dialog.Root>