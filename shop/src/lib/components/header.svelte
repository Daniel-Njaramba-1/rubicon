<script lang="ts">
    import { goto } from "$app/navigation";
    import { page } from "$app/state";
    import { House, Box, ShoppingCart, Heart, User, Package, Receipt } from 'lucide-svelte';

    const MenuItems = [
        { name: "Home", url: "/", icon: House },
        { name: "Products", url:"/products", icon: Box }, 
        { name: "Bundles", url:"/bundles", icon:Box },
        { name: "Cart", url: "/cart", icon: ShoppingCart },
        { name: "Wishlist", url: "/wishlist", icon: Heart },
        { name: "Order", url: "/order", icon: Package },
        { name: "Receipts", url: "/receipts", icon: Receipt },
        { name: "Profile", url: "/profile", icon: User },
    ];

    const currentPathname = $derived(page.url.pathname);
    
    const isActive = $derived((url: string) => {
        if (url === "/" && currentPathname === "/") {
            return true;
        }
        return url !== "/" && currentPathname.startsWith(url);
    });

    function navigateTo(name: string, url: string) {
        goto(url);
    }
</script>

<!-- ========================= MINIMAL HEADER COMPONENT ========================= -->
<header class="header">
    <!-- Brand Section -->
    <div class="brand">
        <a href="/landing" class="brand-link">
            <span class="brand-text">Shop</span>
        </a>
    </div>

    <!-- Navigation Section -->
    <nav class="nav">
        {#each MenuItems as item (item.name)}
            <a 
                href={item.url} 
                class="nav-item"
                class:nav-item--active={isActive(item.url)}
                onclick={() => navigateTo(item.name, item.url)}
            >
                <item.icon size={18} strokeWidth={2} />
                <span class="nav-text">{item.name}</span>
            </a>
        {/each}
    </nav>
</header>

<style>
    /* ========================= RESET & BASE ========================= */
    * {
        box-sizing: border-box;
    }

    /* ========================= HEADER LAYOUT ========================= */
    .header {
        display: flex;
        align-items: center;
        justify-content: space-between;
        
        height: 64px;
        padding: 0 24px;
        margin-bottom: 1px;
        
        background-color: #fff;
        border-bottom: 1px solid #e1e5e9;
        
        position: sticky;
        top: 0;
        z-index: 100;
    }

    /* ========================= BRAND SECTION ========================= */
    .brand {
        display: flex;
        align-items: center;
    }

    .brand-link {
        text-decoration: none;
        color: inherit;
        
        display: flex;
        align-items: center;
        padding: 8px 0;
        
        transition: opacity 0.2s ease;
    }

    .brand-link:hover {
        opacity: 0.7;
    }

    .brand-text {
        font-size: 20px;
        font-weight: 700;
        color: #1976d2;
        letter-spacing: -0.02em;
    }

    /* ========================= NAVIGATION ========================= */
    .nav {
        display: flex;
        align-items: center;
        gap: 8px;
    }

    .nav-item {
        display: flex;
        align-items: center;
        gap: 8px;
        
        padding: 8px 16px;
        border-radius: 4px;
        
        text-decoration: none;
        color: #5f6368;
        font-size: 14px;
        font-weight: 500;
        
        transition: all 0.2s ease;
        position: relative;
    }

    .nav-item:hover {
        background-color: #f8f9fa;
        color: #1976d2;
    }

    .nav-item--active {
        background-color: #e3f2fd;
        color: #1976d2;
        font-weight: 600;
    }

    .nav-text {
        white-space: nowrap;
    }

    /* ========================= RESPONSIVE DESIGN ========================= */
    @media (max-width: 768px) {
        .header {
            padding: 0 16px;
            height: 56px;
        }
        
        .nav {
            gap: 4px;
        }
        
        .nav-item {
            padding: 6px 12px;
            font-size: 13px;
        }
        
        .nav-text {
            display: none;
        }
        
        .nav-item {
            min-width: 44px;
            justify-content: center;
        }
    }

    @media (max-width: 480px) {
        .header {
            padding: 0 12px;
        }
        
        .nav {
            gap: 2px;
        }
        
        .nav-item {
            padding: 6px 8px;
        }
        
        .brand-text {
            font-size: 18px;
        }
    }

    /* ========================= DARK MODE SUPPORT ========================= */
    /* @media (prefers-color-scheme: dark) {
        .header {
            background-color: #1e1e1e;
            border-bottom-color: #333;
        }
        
        .brand-text {
            color: #64b5f6;
        }
        
        .nav-item {
            color: #e0e0e0;
        }
        
        .nav-item:hover {
            background-color: #2d2d2d;
            color: #64b5f6;
        }
        
        .nav-item--active {
            background-color: #1a237e;
            color: #64b5f6;
        }
    } */
</style>