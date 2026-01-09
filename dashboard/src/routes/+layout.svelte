<script lang="ts">
  	import { page } from '$app/state';
  	import Sidebar from '$lib/components/sidebar.svelte';
  	import { Toaster } from "$lib/components/ui/sonner/index.js";
	import '../app.css';
	
	let { children } = $props();
</script>

{#if page.url.pathname.startsWith('/register') || page.url.pathname.startsWith('/login')}
	<main class="">
		{@render children()}
	</main>
{:else}
	<Toaster />

	
	<Sidebar />
	<main class="ml-[60px]">
		{@render children()}
	</main>
{/if}
