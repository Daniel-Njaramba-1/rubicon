<script lang="ts">
    import { onMount } from "svelte";
    import { page } from "$app/stores";
    import { goto } from "$app/navigation";

    import * as Card from "$lib/components/ui/card/index";
    import * as Tabs from "$lib/components/ui/tabs/index";
    import * as Badge from "$lib/components/ui/badge/index";
    import * as Table from "$lib/components/ui/table/index";
    import * as Progress from "$lib/components/ui/progress/index";
    
    import { Button } from "$lib/components/ui/button/index";
    import { Separator } from "$lib/components/ui/separator/index";

    import { 
        ArrowLeft, 
        User, 
        Mail, 
        Phone, 
        MapPin, 
        Calendar, 
        ShoppingCart, 
        DollarSign, 
        Star, 
        Heart, 
        TrendingUp, 
        Eye,
        Clock,
        BarChart3,
        Award,
        Target
    } from "lucide-svelte";

    import { customerStore, customerHelpers, type CustomerDetail } from "$lib/stores/customer";

    // Get customer ID from route params
    let customerId = $derived(Number($page.params.id));
    
    // Customer data and loading states
    let customer: CustomerDetail | null = $state(null);
    let isLoading = $state(true);
    let error = $state<string | null>(null);
    let activeTab = $state("overview");

    onMount(async () => {
        if (customerId) {
            await loadCustomerDetails();
        }
    });

    async function loadCustomerDetails() {
        try {
            isLoading = true;
            error = null;
            
            const response = await customerHelpers.getCustomerById(customerId);
            if (response.success && response.data) {
                customer = response.data;
            } else {
                error = response.error || "Failed to load customer details";
            }
        } catch (err) {
            error = err instanceof Error ? err.message : "An unknown error occurred";
        } finally {
            isLoading = false;
        }
    }

    function formatCurrency(amount: number): string {
        return new Intl.NumberFormat('en-US', {
            style: 'currency',
            currency: 'USD'
        }).format(amount);
    }

    function formatDate(dateString: string): string {
        return new Date(dateString).toLocaleDateString('en-US', {
            year: 'numeric',
            month: 'long',
            day: 'numeric'
        });
    }

    function formatDateTime(dateString: string): string {
        return new Date(dateString).toLocaleString('en-US', {
            year: 'numeric',
            month: 'short',
            day: 'numeric',
            hour: '2-digit',
            minute: '2-digit'
        });
    }

    function getDaysSinceLastPurchase(days: number): string {
        if (days === 0) return "Today";
        if (days === 1) return "Yesterday";
        if (days < 7) return `${days} days ago`;
        if (days < 30) return `${Math.floor(days / 7)} weeks ago`;
        if (days < 365) return `${Math.floor(days / 30)} months ago`;
        return `${Math.floor(days / 365)} years ago`;
    }

    function getDiscountTierColor(tier: string): string {
        switch (tier) {
            case 'high': return 'bg-green-100 text-green-800 border-green-200';
            case 'medium': return 'bg-yellow-100 text-yellow-800 border-yellow-200';
            case 'low': return 'bg-orange-100 text-orange-800 border-orange-200';
            default: return 'bg-gray-100 text-gray-800 border-gray-200';
        }
    }

    function getDiscountTierLabel(tier: string): string {
        switch (tier) {
            case 'high': return 'High Value';
            case 'medium': return 'Medium Value';
            case 'low': return 'Low Value';
            default: return 'No Tier';
        }
    }

    // Subscribe to store
    let storeData = $derived($customerStore);
</script>

<svelte:head>
    <title>{customer ? `${customer.firstname} ${customer.lastname} - Customer Details` : 'Customer Details'} - Dashboard</title>
</svelte:head>

<div class="container mx-auto p-6 space-y-6">
    <!-- Header with Back Button -->
    <div class="flex items-center gap-4">
        <Button variant="outline" size="sm" onclick={() => goto('/customers')}>
            <ArrowLeft class="h-4 w-4 mr-2" />
            Back to Customers
        </Button>
        <div>
            <h1 class="text-3xl font-bold tracking-tight">Customer Details</h1>
            <p class="text-muted-foreground">
                {customer ? `Viewing details for ${customer.firstname} ${customer.lastname}` : 'Loading customer information...'}
            </p>
        </div>
    </div>

    {#if isLoading}
        <div class="flex items-center justify-center py-12">
            <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-primary"></div>
        </div>
    {:else if error}
        <Card.Card>
            <Card.CardContent class="pt-6">
                <div class="text-center py-8 text-destructive">
                    <p class="text-lg font-medium">Error loading customer details</p>
                    <p class="text-sm mt-2">{error}</p>
                    <Button variant="outline" class="mt-4" onclick={loadCustomerDetails}>
                        Try Again
                    </Button>
                </div>
            </Card.CardContent>
        </Card.Card>
    {:else if customer}
        <!-- Customer Overview Cards -->
        <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4">
            <!-- Basic Info -->
            <Card.Card>
                <Card.CardHeader class="pb-3">
                    <Card.CardTitle class="text-sm font-medium text-muted-foreground">Customer Info</Card.CardTitle>
                </Card.CardHeader>
                <Card.CardContent>
                    <div class="flex items-center gap-3">
                        <div class="p-2 bg-primary/10 rounded-full">
                            <User class="h-4 w-4 text-primary" />
                        </div>
                        <div>
                            <p class="font-semibold">{customer.firstname} {customer.lastname}</p>
                            <p class="text-sm text-muted-foreground">@{customer.username}</p>
                        </div>
                    </div>
                </Card.CardContent>
            </Card.Card>

            <!-- Contact Info -->
            <Card.Card>
                <Card.CardHeader class="pb-3">
                    <Card.CardTitle class="text-sm font-medium text-muted-foreground">Contact</Card.CardTitle>
                </Card.CardHeader>
                <Card.CardContent>
                    <div class="space-y-2">
                        <div class="flex items-center gap-2 text-sm">
                            <Mail class="h-3 w-3 text-muted-foreground" />
                            <span>{customer.email}</span>
                        </div>
                        {#if customer.phone}
                            <div class="flex items-center gap-2 text-sm">
                                <Phone class="h-3 w-3 text-muted-foreground" />
                                <span>{customer.phone}</span>
                            </div>
                        {/if}
                    </div>
                </Card.CardContent>
            </Card.Card>

            <!-- Purchase Stats -->
            <Card.Card>
                <Card.CardHeader class="pb-3">
                    <Card.CardTitle class="text-sm font-medium text-muted-foreground">Purchase Stats</Card.CardTitle>
                </Card.CardHeader>
                <Card.CardContent>
                    <div class="space-y-2">
                        <div class="flex items-center gap-2 text-sm">
                            <ShoppingCart class="h-3 w-3 text-muted-foreground" />
                            <span>{customer.total_orders} orders</span>
                        </div>
                        <div class="flex items-center gap-2 text-sm">
                            <DollarSign class="h-3 w-3 text-muted-foreground" />
                            <span>{formatCurrency(customer.total_spent)}</span>
                        </div>
                    </div>
                </Card.CardContent>
            </Card.Card>

            <!-- Status -->
            <Card.Card>
                <Card.CardHeader class="pb-3">
                    <Card.CardTitle class="text-sm font-medium text-muted-foreground">Status</Card.CardTitle>
                </Card.CardHeader>
                <Card.CardContent>
                    <div class="flex items-center gap-2">
                        <Badge.Badge variant={customer.is_active ? "default" : "secondary"}>
                            {customer.is_active ? "Active" : "Inactive"}
                        </Badge.Badge>
                        {#if customer.email_verified_at}
                            <Badge.Badge variant="outline">Verified</Badge.Badge>
                        {/if}
                    </div>
                </Card.CardContent>
            </Card.Card>
        </div>

        <!-- Main Content Tabs -->
        <Tabs.Tabs bind:value={activeTab} class="w-full">
            <Tabs.TabsList class="grid w-full grid-cols-4">
                <Tabs.TabsTrigger value="overview">Overview</Tabs.TabsTrigger>
                <Tabs.TabsTrigger value="analytics">Analytics</Tabs.TabsTrigger>
                <Tabs.TabsTrigger value="purchases">Purchase History</Tabs.TabsTrigger>
                <Tabs.TabsTrigger value="engagement">Engagement</Tabs.TabsTrigger>
            </Tabs.TabsList>

            <!-- Overview Tab -->
            <Tabs.TabsContent value="overview" class="space-y-6">
                <div class="grid grid-cols-1 lg:grid-cols-2 gap-6">
                    <!-- Personal Information -->
                    <Card.Card>
                        <Card.CardHeader>
                            <Card.CardTitle>Personal Information</Card.CardTitle>
                        </Card.CardHeader>
                        <Card.CardContent class="space-y-4">
                            <div class="grid grid-cols-2 gap-4">
                                <div>
                                    <label for="" class="text-sm font-medium text-muted-foreground">First Name</label>
                                    <p class="text-sm">{customer.firstname}</p>
                                </div>
                                <div>
                                    <label for="" class="text-sm font-medium text-muted-foreground">Last Name</label>
                                    <p class="text-sm">{customer.lastname}</p>
                                </div>
                            </div>
                            <div>
                                <label for="" class="text-sm font-medium text-muted-foreground">Username</label>
                                <p class="text-sm">@{customer.username}</p>
                            </div>
                            <div>
                                <label for="" class="text-sm font-medium text-muted-foreground">Email</label>
                                <p class="text-sm">{customer.email}</p>
                            </div>
                            {#if customer.phone}
                                <div>
                                    <label for="" class="text-sm font-medium text-muted-foreground">Phone</label>
                                    <p class="text-sm">{customer.phone}</p>
                                </div>
                            {/if}
                            {#if customer.address}
                                <div>
                                    <label for="" class="text-sm font-medium text-muted-foreground">Address</label>
                                    <p class="text-sm">{customer.address}</p>
                                </div>
                            {/if}
                            <div>
                                <label for="" class="text-sm font-medium text-muted-foreground">Member Since</label>
                                <p class="text-sm">{formatDate(customer.created_at)}</p>
                            </div>
                        </Card.CardContent>
                    </Card.Card>

                    <!-- Account Statistics -->
                    <Card.Card>
                        <Card.CardHeader>
                            <Card.CardTitle>Account Statistics</Card.CardTitle>
                        </Card.CardHeader>
                        <Card.CardContent class="space-y-4">
                            <div class="space-y-3">
                                <div class="flex justify-between items-center">
                                    <span class="text-sm">Total Orders</span>
                                    <span class="font-medium">{customer.total_orders}</span>
                                </div>
                                <Progress.Progress value={(customer.total_orders / 100) * 100} class="h-2" />
                            </div>
                            
                            <div class="space-y-3">
                                <div class="flex justify-between items-center">
                                    <span class="text-sm">Total Spent</span>
                                    <span class="font-medium">{formatCurrency(customer.total_spent)}</span>
                                </div>
                                <Progress.Progress value={(customer.total_spent / 10000) * 100} class="h-2" />
                            </div>

                            <div class="space-y-3">
                                <div class="flex justify-between items-center">
                                    <span class="text-sm">Average Order Value</span>
                                    <span class="font-medium">{formatCurrency(customer.average_order_value)}</span>
                                </div>
                                <Progress.Progress value={(customer.average_order_value / 500) * 100} class="h-2" />
                            </div>

                            <div class="space-y-3">
                                <div class="flex justify-between items-center">
                                    <span class="text-sm">Days Since Last Purchase</span>
                                    <span class="font-medium">{customer.days_since_last_purchase}</span>
                                </div>
                                <Progress.Progress value={Math.max(0, 100 - (customer.days_since_last_purchase / 365) * 100)} class="h-2" />
                            </div>
                        </Card.CardContent>
                    </Card.Card>
                </div>
            </Tabs.TabsContent>

            <!-- Analytics Tab -->
            <Tabs.TabsContent value="analytics" class="space-y-6">
                <div class="grid grid-cols-1 lg:grid-cols-2 gap-6">
                    <!-- Interest Rankings -->
                    <Card.Card>
                        <Card.CardHeader>
                            <Card.CardTitle>Product Interest Rankings</Card.CardTitle>
                            <Card.CardDescription>Top products by customer interest score</Card.CardDescription>
                        </Card.CardHeader>
                        <Card.CardContent>
                            {#if customer.interest_rankings && customer.interest_rankings.length > 0}
                                <div class="space-y-3">
                                    {#each customer.interest_rankings.slice(0, 5) as ranking}
                                        <div class="flex items-center justify-between p-3 border rounded-lg">
                                            <div class="flex items-center gap-3">
                                                <div class="p-2 bg-primary/10 rounded-full">
                                                    <Target class="h-3 w-3 text-primary" />
                                                </div>
                                                <div>
                                                    <p class="text-sm font-medium">Product #{ranking.product_id}</p>
                                                    <p class="text-xs text-muted-foreground">
                                                        Score: {ranking.composite_interest_score.toFixed(2)}
                                                    </p>
                                                </div>
                                            </div>
                                            <Badge.Badge class={getDiscountTierColor(ranking.discount_tier)}>
                                                {getDiscountTierLabel(ranking.discount_tier)}
                                            </Badge.Badge>
                                        </div>
                                    {/each}
                                </div>
                            {:else}
                                <p class="text-sm text-muted-foreground text-center py-4">
                                    No interest rankings available
                                </p>
                            {/if}
                        </Card.CardContent>
                    </Card.Card>

                    <!-- Engagement Metrics -->
                    <Card.Card>
                        <Card.CardHeader>
                            <Card.CardTitle>Engagement Metrics</Card.CardTitle>
                            <Card.CardDescription>Customer interaction and engagement data</Card.CardDescription>
                        </Card.CardHeader>
                        <Card.CardContent class="space-y-4">
                            <div class="grid grid-cols-2 gap-4">
                                <div class="text-center p-4 border rounded-lg">
                                    <div class="text-2xl font-bold text-primary">{customer.reviews_written}</div>
                                    <div class="text-sm text-muted-foreground">Reviews Written</div>
                                </div>
                                <div class="text-center p-4 border rounded-lg">
                                    <div class="text-2xl font-bold text-green-600">{customer.wishlist_items?.length || 0}</div>
                                    <div class="text-sm text-muted-foreground">Wishlist Items</div>
                                </div>
                            </div>
                            
                            <div class="space-y-3">
                                <div class="flex justify-between items-center">
                                    <span class="text-sm">Discounts Offered</span>
                                    <span class="font-medium">{customer.discounts_offered}</span>
                                </div>
                                <Progress.Progress value={(customer.discounts_offered / 10) * 100} class="h-2" />
                            </div>

                            <div class="space-y-3">
                                <div class="flex justify-between items-center">
                                    <span class="text-sm">Discounts Used</span>
                                    <span class="font-medium">{customer.discounts_used}</span>
                                </div>
                                <Progress.Progress value={(customer.discounts_used / 10) * 100} class="h-2" />
                            </div>
                        </Card.CardContent>
                    </Card.Card>
                </div>
            </Tabs.TabsContent>

            <!-- Purchase History Tab -->
            <Tabs.TabsContent value="purchases" class="space-y-6">
                <Card.Card>
                    <Card.CardHeader>
                        <Card.CardTitle>Purchase Frequency Analysis</Card.CardTitle>
                        <Card.CardDescription>Detailed analysis of customer purchase patterns</Card.CardDescription>
                    </Card.CardHeader>
                    <Card.CardContent>
                        {#if customer.purchase_frequency && customer.purchase_frequency.length > 0}
                            <div class="rounded-md border">
                                <Table.Table>
                                    <Table.TableHeader>
                                        <Table.TableRow>
                                            <Table.TableHead>Product ID</Table.TableHead>
                                            <Table.TableHead>Purchase Count</Table.TableHead>
                                            <Table.TableHead>Frequency Score</Table.TableHead>
                                            <Table.TableHead>Frequency Rank</Table.TableHead>
                                            <Table.TableHead>Last Purchase</Table.TableHead>
                                        </Table.TableRow>
                                    </Table.TableHeader>
                                    <Table.TableBody>
                                        {#each customer.purchase_frequency as purchase}
                                            <Table.TableRow>
                                                <Table.TableCell class="font-medium">
                                                    #{purchase.product_id}
                                                </Table.TableCell>
                                                <Table.TableCell>{purchase.purchase_count}</Table.TableCell>
                                                <Table.TableCell>
                                                    <div class="flex items-center gap-2">
                                                        <BarChart3 class="h-4 w-4 text-muted-foreground" />
                                                        {purchase.frequency_score.toFixed(2)}
                                                    </div>
                                                </Table.TableCell>
                                                <Table.TableCell>
                                                    <Badge.Badge variant="outline">
                                                        #{purchase.frequency_rank}
                                                    </Badge.Badge>
                                                </Table.TableCell>
                                                <Table.TableCell>
                                                    {formatDateTime(purchase.last_purchase_at)}
                                                </Table.TableCell>
                                            </Table.TableRow>
                                        {/each}
                                    </Table.TableBody>
                                </Table.Table>
                            </div>
                        {:else}
                            <p class="text-sm text-muted-foreground text-center py-8">
                                No purchase frequency data available
                            </p>
                        {/if}
                    </Card.CardContent>
                </Card.Card>
            </Tabs.TabsContent>

            <!-- Engagement Tab -->
            <Tabs.TabsContent value="engagement" class="space-y-6">
                <div class="grid grid-cols-1 lg:grid-cols-2 gap-6">
                    <!-- Page Views -->
                    <Card.Card>
                        <Card.CardHeader>
                            <Card.CardTitle>Page View Analytics</Card.CardTitle>
                            <Card.CardDescription>Customer browsing behavior and time spent</Card.CardDescription>
                        </Card.CardHeader>
                        <Card.CardContent>
                            {#if customer.page_views && customer.page_views.length > 0}
                                <div class="space-y-3">
                                    {#each customer.page_views.slice(0, 5) as view}
                                        <div class="p-3 border rounded-lg">
                                            <div class="flex justify-between items-start mb-2">
                                                <span class="text-sm font-medium">Product #{view.product_id}</span>
                                                <span class="text-xs text-muted-foreground">{view.view_count} views</span>
                                            </div>
                                            <div class="space-y-1 text-xs text-muted-foreground">
                                                <div class="flex justify-between">
                                                    <span>Total Time:</span>
                                                    <span>{Math.round(view.total_time_spent / 60)} min</span>
                                                </div>
                                                <div class="flex justify-between">
                                                    <span>Avg Time/View:</span>
                                                    <span>{Math.round(view.avg_time_per_view)} sec</span>
                                                </div>
                                                <div class="flex justify-between">
                                                    <span>Bounce Rate:</span>
                                                    <span>{(view.bounce_rate * 100).toFixed(1)}%</span>
                                                </div>
                                            </div>
                                        </div>
                                    {/each}
                                </div>
                            {:else}
                                <p class="text-sm text-muted-foreground text-center py-4">
                                    No page view data available
                                </p>
                            {/if}
                        </Card.CardContent>
                    </Card.Card>

                    <!-- Search Queries -->
                    <Card.Card>
                        <Card.CardHeader>
                            <Card.CardTitle>Search Behavior</Card.CardTitle>
                            <Card.CardDescription>Customer search patterns and preferences</Card.CardDescription>
                        </Card.CardHeader>
                        <Card.CardContent>
                            {#if customer.search_queries && customer.search_queries.length > 0}
                                <div class="space-y-3">
                                    {#each customer.search_queries.slice(0, 5) as query}
                                        <div class="p-3 border rounded-lg">
                                            <div class="flex justify-between items-start mb-2">
                                                <span class="text-sm font-medium">"{query.query}"</span>
                                                <span class="text-xs text-muted-foreground">{query.search_count} searches</span>
                                            </div>
                                            <div class="space-y-1 text-xs text-muted-foreground">
                                                <div class="flex justify-between">
                                                    <span>Clicks:</span>
                                                    <span>{query.clicks_count}</span>
                                                </div>
                                                <div class="flex justify-between">
                                                    <span>CTR:</span>
                                                    <span>{(query.click_through_rate * 100).toFixed(1)}%</span>
                                                </div>
                                                <div class="flex justify-between">
                                                    <span>Last Search:</span>
                                                    <span>{formatDate(query.last_search_date)}</span>
                                                </div>
                                            </div>
                                        </div>
                                    {/each}
                                </div>
                            {:else}
                                <p class="text-sm text-muted-foreground text-center py-4">
                                    No search query data available
                                </p>
                            {/if}
                        </Card.CardContent>
                    </Card.Card>
                </div>
            </Tabs.TabsContent>
        </Tabs.Tabs>
    {/if}
</div>

<style>
    .animate-spin {
        animation: spin 1s linear infinite;
    }
    
    @keyframes spin {
        from {
            transform: rotate(0deg);
        }
        to {
            transform: rotate(360deg);
        }
    }
</style>
