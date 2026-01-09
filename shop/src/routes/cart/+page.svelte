<script lang="ts">
    import { onMount } from "svelte";
    import { goto } from "$app/navigation";

    import * as Card from "$lib/components/ui/card/index";
    import { Button } from "$lib/components/ui/button/index";

    import { cartHelpers, type Cart, type CartItem } from "$lib/stores/order";

    let cart: Cart | null = null;
    let loading = false;
    let error: string | null = null;

    async function loadCart() {
        loading = true;
        error = null;
        const res = await cartHelpers.fetchCart();
        if (res.success && res.data) {
            cart = res.data;
        } else {
            error = res.error || "Failed to load cart";
        }
        loading = false;
    }

    onMount(loadCart);

    async function handleGenerateOrder() {
        const res = await cartHelpers.generateOrder();
        if (!res.success) {
            alert(res.error || "Failed to generate order");
            return;
        }
        goto("/order");
    }
</script>

<div class="container mx-auto py-8 px-4">
    <h1 class="text-2xl font-bold mb-6">Your Cart</h1>

    {#if loading}
        <div class="flex justify-center items-center h-32">
            <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-gray-900"></div>
        </div>
    {:else if error}
        <div class="border border-red-300 bg-red-50 p-4 rounded-lg text-red-800">{error}</div>
    {:else if !cart || cart.items.length === 0}
        <div class="text-gray-600">Your cart is empty.</div>
    {:else}
        <Card.Root>
            <Card.Content class="p-6 space-y-4">
                {#each cart.items as item (item.id)}
                    <div class="flex items-center justify-between border-b pb-4">
                        <div class="flex items-center gap-4">
                            {#if item.product_image}
                                <img src={item.product_image} alt={item.product_name} class="w-16 h-16 object-cover rounded" />
                            {:else}
                                <div class="w-16 h-16 bg-gray-200 rounded flex items-center justify-center text-xs text-gray-500">No image</div>
                            {/if}
                            <div>
                                <div class="font-medium">{item.product_name}</div>
                                <div class="text-sm text-gray-500">Qty: {item.quantity}</div>
                            </div>
                        </div>
                        <div class="text-right">
                            {#if item.discounted_price}
                                <div class="font-semibold">${item.discounted_price}</div>
                                <div class="text-xs text-gray-500 line-through">Ksh{item.product_base_price}</div>
                            {:else}
                                <div class="font-semibold">Ksh{item.product_base_price}</div>
                            {/if}
                            <div class="text-sm text-gray-600">Line: Ksh{item.item_total}</div>
                        </div>
                    </div>
                {/each}

                <div class="flex items-center justify-end gap-8 pt-4">
                    <div class="text-right">
                        <div class="text-sm text-gray-500">Subtotal</div>
                        <div class="font-medium">Ksh{cart.subtotal_before_discount}</div>
                    </div>
                    <div class="text-right">
                        <div class="text-sm text-gray-500">Discounts</div>
                        <div class="font-medium text-green-700">-Ksh{cart.total_discount_amount}</div>
                    </div>
                    <div class="text-right">
                        <div class="text-sm text-gray-500">Total</div>
                        <div class="text-xl font-bold">Ksh{cart.total_amount}</div>
                    </div>
                </div>

                <div class="flex justify-end">
                    <Button onclick={handleGenerateOrder}>Generate Order</Button>
                </div>
            </Card.Content>
        </Card.Root>
    {/if}
</div>
