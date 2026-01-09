<script lang="ts">
    import { onMount } from "svelte";
    import * as Card from "$lib/components/ui/card/index";
    import { Button } from "$lib/components/ui/button/index";

    import { cartHelpers, type Receipt } from "$lib/stores/order";

    let receipts: Receipt[] = [];
    let loading = false;
    let error: string | null = null;

    // simple pagination
    let limit = 20;
    let offset = 0;

    async function loadReceipts() {
        loading = true;
        error = null;
        const res = await cartHelpers.getReceipts(limit, offset);
        if (res.success && res.data) {
            receipts = res.data;
        } else {
            error = res.error || "Failed to load receipts";
        }
        loading = false;
    }

    onMount(loadReceipts);

    async function handleNext() {
        offset += limit;
        await loadReceipts();
    }

    async function handlePrev() {
        offset = Math.max(0, offset - limit);
        await loadReceipts();
    }
</script>

<div class="container mx-auto py-8 px-4">
    <div class="flex items-center justify-between mb-6">
        <h1 class="text-2xl font-bold">Receipts</h1>
        <div class="flex gap-2">
            <Button variant="outline" onclick={handlePrev} disabled={offset === 0}>Previous</Button>
            <Button variant="outline" onclick={handleNext}>Next</Button>
        </div>
    </div>

    {#if loading}
        <div class="flex justify-center items-center h-32">
            <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-gray-900"></div>
        </div>
    {:else if error}
        <div class="border border-red-300 bg-red-50 p-4 rounded-lg text-red-800">{error}</div>
    {:else if receipts.length === 0}
        <div class="text-gray-600">No receipts found.</div>
    {:else}
        <div class="space-y-4">
            {#each receipts as r (r.id)}
                <Card.Root>
                    <Card.Content class="p-6">
                        <div class="flex items-center justify-between">
                            <div>
                                <div class="text-sm text-gray-500">Receipt #{r.id}</div>
                                <div class="text-sm text-gray-500">Status: {r.status}</div>
                                <div class="text-xs text-gray-500">{new Date(r.created_at).toLocaleString()}</div>
                            </div>
                            <div class="text-right">
                                <div class="text-sm text-gray-500">Subtotal</div>
                                <div class="font-medium">Ksh{r.subtotal_before_discount}</div>
                                <div class="text-sm text-gray-500">Discounts</div>
                                <div class="font-medium text-green-700">-Ksh{r.total_discount_amount}</div>
                                <div class="text-sm text-gray-500">Total</div>
                                <div class="text-xl font-bold">Ksh{r.total_amount}</div>
                            </div>
                        </div>
                    </Card.Content>
                </Card.Root>
            {/each}
        </div>
    {/if}
</div>
