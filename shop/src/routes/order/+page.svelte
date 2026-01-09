<script lang="ts">
    import { onMount } from "svelte";
    import * as Card from "$lib/components/ui/card/index";
    import * as Dialog from "$lib/components/ui/dialog/index";
    import { Button } from "$lib/components/ui/button/index";

    import { cartHelpers, type Order } from "$lib/stores/order";

    let order: Order | null = null;
    let loading = false;
    let error: string | null = null;

    // Payment dialog state
    let isPaymentOpen = false;
    let paymentMethod: string = "";
    let transactionId: string = "";
    let paying = false;

    async function loadOrder() {
        loading = true;
        error = null;
        const res = await cartHelpers.getCurrentOrder();
        if (res.success && res.data) {
            order = res.data;
        } else {
            error = res.error || "Failed to load order";
        }
        loading = false;
    }

    onMount(loadOrder);

    async function handlePay() {
        if (!order) return;
        paying = true;
        console.log(paymentMethod, transactionId)
        const res = await cartHelpers.payForOrder(paymentMethod, transactionId);
        paying = false;
        if (!res.success) {
            alert(res.error || "Payment failed");
            return;
        }
        isPaymentOpen = false;
        await loadOrder();
        alert("Payment successful");
    }
</script>

<div class="container mx-auto py-8 px-4">
    <h1 class="text-2xl font-bold mb-6">Your Order</h1>

    {#if loading}
        <div class="flex justify-center items-center h-32">
            <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-gray-900"></div>
        </div>
    {:else if error}
        <div class="border border-red-300 bg-red-50 p-4 rounded-lg text-red-800">{error}</div>
    {:else if !order}
        <div class="text-gray-600">No pending order found.</div>
    {:else}
        <Card.Root>
            <Card.Content class="p-6 space-y-4">
                <div class="flex items-center justify-between">
                    <div>
                        <div class="text-sm text-gray-500">Order # {order.id}</div>
                        <div class="text-sm text-gray-500">Status: {order.status}</div>
                    </div>
                    <div class="text-right">
                        <div class="text-sm text-gray-500">Subtotal</div>
                        <div class="font-medium">${order.subtotal_before_discount}</div>
                        <div class="text-sm text-gray-500">Discounts</div>
                        <div class="font-medium text-green-700">-${order.total_discount_amount}</div>
                        <div class="text-sm text-gray-500">Total</div>
                        <div class="text-xl font-bold">${order.total_amount}</div>
                    </div>
                </div>

                <div class="space-y-3">
                    <div class="font-semibold">Items</div>
                    {#each order.single_items as item (item.id)}
                        <div class="flex items-center justify-between border-b pb-3">
                            <div>
                                <div class="font-medium">{item.product_name}</div>
                                <div class="text-sm text-gray-500">Qty: {item.quantity}</div>
                            </div>
                            <div class="text-right">
                                {#if item.discount_amount > 0}
                                    <div class="font-semibold">${item.unit_price}</div>
                                    <div class="text-xs text-gray-500 line-through">${item.original_unit_price}</div>
                                {:else}
                                    <div class="font-semibold">${item.unit_price}</div>
                                {/if}
                                <div class="text-sm text-gray-600">Line: ${item.line_total}</div>
                            </div>
                        </div>
                    {/each}

                    {#if order.bundle_items && order.bundle_items.length > 0}
                        <div class="pt-2">
                            <div class="font-semibold">Bundles</div>
                            {#each order.bundle_items as b (b.id)}
                                <div class="border rounded p-3 mt-2">
                                    <div class="flex items-center justify-between">
                                        <div class="text-sm text-gray-600">Bundle #{b.id}</div>
                                        <div class="text-right">
                                            <div class="text-sm text-gray-500">Original</div>
                                            <div class="font-medium">${b.bundle_original_total}</div>
                                            <div class="text-sm text-gray-500">Discount</div>
                                            <div class="font-medium text-green-700">-${b.bundle_discount_amount}</div>
                                            <div class="text-sm text-gray-500">Final</div>
                                            <div class="font-semibold">${b.bundle_final_total}</div>
                                        </div>
                                    </div>
                                    <div class="mt-2 space-y-1">
                                        {#each b.products as p (p.id)}
                                            <div class="flex items-center justify-between text-sm">
                                                <div>{p.quantity} × #{p.product_id}</div>
                                                <div>${p.line_total}</div>
                                            </div>
                                        {/each}
                                    </div>
                                </div>
                            {/each}
                        </div>
                    {/if}
                </div>

                <div class="flex justify-end">
                    {#if order.status === 'pending'}
                        <Button onclick={() => isPaymentOpen = true}>Pay Now</Button>
                    {/if}
                </div>
            </Card.Content>
        </Card.Root>

        <Dialog.Root open={isPaymentOpen} onOpenChange={(v: boolean) => isPaymentOpen = v}>
            <Dialog.Content>
                <Dialog.Header>
                    <Dialog.Title>Complete Payment</Dialog.Title>
                    <Dialog.Description>Choose a payment method and confirm.</Dialog.Description>
                </Dialog.Header>

                <div class="space-y-4">
                    <div>
                        <label class="text-sm font-medium" for="payment-method">Payment Method</label>
                        <select id="payment-method" class="mt-1 block w-full border rounded px-3 py-2" bind:value={paymentMethod}>
                            <option value="credit_card">Credit Card</option>
                            <option value="paypal">Paypal</option>
                            <option value="bank_transfer">Bank Transfer</option>
                            <option value="cash">Cash</option>
                        </select>
                    </div>
                    <div>
                        <label class="text-sm font-medium" for="transaction-id">Transaction ID (optional)</label>
                        <input id="transaction-id" class="mt-1 block w-full border rounded px-3 py-2" bind:value={transactionId} placeholder="If provided by gateway" />
                    </div>
                </div>

                <Dialog.Footer class="mt-6">
                    <Button variant="outline" onclick={() => isPaymentOpen = false}>Cancel</Button>
                    <Button onclick={handlePay} disabled={paying}>{paying ? 'Processing...' : 'Pay'}</Button>
                </Dialog.Footer>
            </Dialog.Content>
        </Dialog.Root>
    {/if}
</div>
