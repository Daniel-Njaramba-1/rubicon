<script lang="ts">
    import { onMount } from "svelte";
    import { goto } from "$app/navigation";

    import * as Table from "$lib/components/ui/table/index";
    import { Button } from "$lib/components/ui/button/index";
    import { ChevronLeft, ChevronRight, ShoppingCart, DollarSign, Star } from "lucide-svelte";

    import { customerStore, customerHelpers } from "$lib/stores/customer";

    // Pagination state
    let currentPage = $state<number>(1);
    let perPage = $state<number>(12);

    // Loading and error states
    let isFetching = $state<boolean>(false);

    // Store subscription
    let storeState = $state<any>({});
    customerStore.subscribe(value => {
        storeState = value;
    });

    // Load customers on mount
    onMount(() => {
        loadCustomers();
    });

    async function loadCustomers() {
        isFetching = true;
        try {
            await customerHelpers.getAllCustomers(currentPage, { per_page: perPage });
        } catch (error) {
            console.error("Failed to load customers:", error);
        }
        isFetching = false;
    }

    async function handlePageChange(page: number) {
        currentPage = page;
        await loadCustomers();
    }

    async function handleUpdatePurchaseFrequencies() {
        const result = await customerHelpers.updatePurchaseFrequencies();
        if (result.success) {
            console.log("✅", result.message);
            await loadCustomers();
        } else {
            console.error("❌", result.message);
        }
    }

    async function handleComputeFrequencyScoresAndRanks() {
        const result = await customerHelpers.computeFrequencyScoresAndRanks();
        if (result.success) {
            console.log("✅", result.message);
            await loadCustomers();
        } else {
            console.error("❌", result.message);
        }
    }

    async function handleComputeCustomerRankings() {
        const result = await customerHelpers.computeCustomerRankings();
        if (result.success) {
            console.log("✅", result.message);
            await loadCustomers();
        } else {
            console.error("❌", result.message);
        }
    }

    function handleRowClick(customer: any, event: MouseEvent) {
        const target = event.target as HTMLElement;
        if (target.closest("button")) return;
        goto(`/admin/customers/${customer.customer_id}`);
    }

    function formatCurrency(amount: number): string {
        return new Intl.NumberFormat("en-KE", {
            style: "currency",
            currency: "KSH"
        }).format(amount);
    }

    function formatDate(dateString: string): string {
        return new Intl.DateTimeFormat("en-US", {
            year: "numeric",
            month: "short",
            day: "numeric"
        }).format(new Date(dateString));
    }
</script>

<div class="container mx-auto py-8 px-4">
    <h2 class="text-2xl font-bold mb-6">Customers</h2>

    <div class="flex gap-3 mb-6">
    <Button 
        onclick={handleUpdatePurchaseFrequencies} 
        disabled={isFetching || storeState.isLoading}
    >
        Update Purchase Frequencies
    </Button>

    <Button 
        onclick={handleComputeFrequencyScoresAndRanks} 
        disabled={isFetching || storeState.isLoading}
    >
        Compute Frequency Scores & Ranks
    </Button>

    <Button 
        onclick={handleComputeCustomerRankings} 
        disabled={isFetching || storeState.isLoading}
    >
        Compute Customer Rankings
    </Button>
</div>

    {#if isFetching && (!storeState.customers || storeState.customers.length === 0)}
        <div class="flex justify-center items-center h-48">
            <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-gray-900"></div>
        </div>
    {:else if storeState.error}
        <div class="border border-red-300 bg-red-50 p-4 rounded-lg text-red-800">
            Error: {storeState.error}
        </div>
    {:else if !storeState.customers || storeState.customers.length === 0}
        <div class="text-center py-12 text-gray-500">
            No customers found
        </div>
    {:else}
        <div class="bg-white shadow-md rounded-lg overflow-hidden">
            <Table.Root>
                <Table.Header>
                    <Table.Row>
                        <Table.Head class="w-20">ID</Table.Head>
                        <Table.Head>Customer</Table.Head>
                        <Table.Head>Contact</Table.Head>
                        <Table.Head class="text-right">Orders</Table.Head>
                        <Table.Head class="text-right">Total Spent</Table.Head>
                        <Table.Head class="text-center">Reviews</Table.Head>
                        <Table.Head class="text-right">Joined</Table.Head>
                    </Table.Row>
                </Table.Header>
                <Table.Body>
                    {#each storeState.customers as customer (customer.customer_id)}
                        <Table.Row 
                            class="hover:bg-gray-50 cursor-pointer"
                            onclick={(event) => handleRowClick(customer, event)}
                        >
                            <Table.Cell class="font-medium">{customer.customer_id}</Table.Cell>
                            <Table.Cell>
                                <div>
                                    <div class="font-medium">{customer.firstname} {customer.lastname}</div>
                                    <div class="text-sm text-gray-500">@{customer.username}</div>
                                </div>
                            </Table.Cell>
                            <Table.Cell>
                                <div>
                                    <div class="text-sm">{customer.email}</div>
                                    {#if customer.phone}
                                        <div class="text-sm text-gray-500">{customer.phone}</div>
                                    {/if}
                                </div>
                            </Table.Cell>
                            <Table.Cell class="text-right">
                                <div class="flex items-center justify-end gap-1">
                                    <ShoppingCart class="h-4 w-4 text-gray-500" />
                                    <span class="font-medium">{customer.total_orders}</span>
                                </div>
                            </Table.Cell>
                            <Table.Cell class="text-right">
                                <div class="flex items-center justify-end gap-1">
                                    <DollarSign class="h-4 w-4 text-gray-500" />
                                    <span class="font-medium">{formatCurrency(customer.total_spent)}</span>
                                </div>
                            </Table.Cell>
                            <Table.Cell class="text-center">
                                <div class="flex items-center justify-center gap-1">
                                    <Star class="h-4 w-4 text-gray-500" />
                                    <span>{customer.reviews_written}</span>
                                </div>
                            </Table.Cell>
                            <Table.Cell class="text-right">
                                <span class="text-sm text-gray-500">{formatDate(customer.join_date)}</span>
                            </Table.Cell>
                        </Table.Row>
                    {/each}
                </Table.Body>
            </Table.Root>
        </div>
    {/if}

    <!-- Pagination -->
    {#if storeState.currentPage && storeState.currentPage.total_pages > 1}
        <div class="flex items-center justify-between mt-6">
            <div class="text-sm text-gray-500">
                Showing {((storeState.currentPage.page - 1) * storeState.currentPage.per_page) + 1} 
                to {Math.min(storeState.currentPage.page * storeState.currentPage.per_page, storeState.currentPage.total)} 
                of {storeState.currentPage.total} customers
            </div>
            
            <div class="flex items-center gap-2">
                <Button
                    variant="outline"
                    size="sm"
                    onclick={() => handlePageChange(currentPage - 1)}
                    disabled={!storeState.currentPage.has_prev || isFetching}
                >
                    <ChevronLeft class="h-4 w-4" />
                    Previous
                </Button>
                
                <div class="text-sm font-medium px-3">
                    Page {storeState.currentPage.page} of {storeState.currentPage.total_pages}
                </div>
                
                <Button
                    variant="outline"
                    size="sm"
                    onclick={() => handlePageChange(currentPage + 1)}
                    disabled={!storeState.currentPage.has_next || isFetching}
                >
                    Next
                    <ChevronRight class="h-4 w-4" />
                </Button>
            </div>
        </div>
    {/if}
</div>
