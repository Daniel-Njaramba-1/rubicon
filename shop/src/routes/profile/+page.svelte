<script lang="ts">
    import { onMount } from "svelte";
    import * as Card from "$lib/components/ui/card/index";
    import * as Dialog from "$lib/components/ui/dialog/index";
    import { Button } from "$lib/components/ui/button/index";

    import { auth, authHelpers } from "$lib/stores/auth";

    type Profile = {
        id: number;
        customer_id: number;
        firstname?: string | null;
        lastname?: string | null;
        phone?: string | null;
        address?: string | null;
        created_at: string;
        updated_at: string;
    };

    let profile: Profile | null = null;
    let loading = false;
    let error: string | null = null;

    // Create profile dialog state
    let isCreateOpen = false;
    let firstname = "";
    let lastname = "";
    let phone = "";
    let address = "";
    let creating = false;

    async function loadProfile() {
        loading = true;
        error = null;
        const res = await authHelpers.getProfile();
        if ((res as any).error) {
            profile = null;
            error = (res as any).error;
        } else {
            profile = res as Profile;
        }
        loading = false;
    }

    onMount(loadProfile);

    async function handleCreateProfile() {
        const user = $auth.user;
        if (!user) return;
        creating = true;
        const res = await authHelpers.createProfile(user.id, firstname, lastname, phone, address);
        creating = false;
        if ((res as any).error) {
            alert((res as any).error || "Failed to create profile");
            return;
        }
        isCreateOpen = false;
        await loadProfile();
    }

    function handleLogout() {
        authHelpers.logout();
    }
</script>

<div class="container mx-auto py-8 px-4">
    <div class="flex items-center justify-between mb-6">
        <h1 class="text-2xl font-bold">Profile</h1>
        <Button variant="outline" onclick={handleLogout}>Log out</Button>
    </div>

    {#if loading}
        <div class="flex justify-center items-center h-32">
            <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-gray-900"></div>
        </div>
    {:else if profile}
        <Card.Root>
            <Card.Content class="p-6 space-y-4">
                <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
                    <div>
                        <div class="text-sm text-gray-500">Name</div>
                        <div class="font-medium">{profile.firstname || '-'} {profile.lastname || ''}</div>
                    </div>
                    <div>
                        <div class="text-sm text-gray-500">Phone</div>
                        <div class="font-medium">{profile.phone || '-'}</div>
                    </div>
                    <div class="md:col-span-2">
                        <div class="text-sm text-gray-500">Address</div>
                        <div class="font-medium">{profile.address || '-'}</div>
                    </div>
                </div>
                <div class="text-xs text-gray-500">Updated {new Date(profile.updated_at).toLocaleString()}</div>
            </Card.Content>
        </Card.Root>
    {:else}
        <div class="border rounded p-6 bg-gray-50">
            <div class="mb-2 font-medium">No profile found</div>
            <div class="mb-4 text-sm text-gray-600">Create your profile to speed up checkout.</div>
            <Button onclick={() => isCreateOpen = true}>Create Profile</Button>
        </div>

        <Dialog.Root open={isCreateOpen} onOpenChange={(v: boolean) => isCreateOpen = v}>
            <Dialog.Content>
                <Dialog.Header>
                    <Dialog.Title>Create Profile</Dialog.Title>
                    <Dialog.Description>Fill in your details.</Dialog.Description>
                </Dialog.Header>
                <div class="space-y-4">
                    <div>
                        <label class="text-sm font-medium" for="firstname">First name</label>
                        <input id="firstname" class="mt-1 block w-full border rounded px-3 py-2" bind:value={firstname} />
                    </div>
                    <div>
                        <label class="text-sm font-medium" for="lastname">Last name</label>
                        <input id="lastname" class="mt-1 block w-full border rounded px-3 py-2" bind:value={lastname} />
                    </div>
                    <div>
                        <label class="text-sm font-medium" for="phone">Phone</label>
                        <input id="phone" class="mt-1 block w-full border rounded px-3 py-2" bind:value={phone} />
                    </div>
                    <div>
                        <label class="text-sm font-medium" for="address">Address</label>
                        <textarea id="address" class="mt-1 block w-full border rounded px-3 py-2" rows="3" bind:value={address}></textarea>
                    </div>
                </div>
                <Dialog.Footer class="mt-6">
                    <Button variant="outline" onclick={() => isCreateOpen = false}>Cancel</Button>
                    <Button onclick={handleCreateProfile} disabled={creating}>{creating ? 'Creating...' : 'Create'}</Button>
                </Dialog.Footer>
            </Dialog.Content>
        </Dialog.Root>
    {/if}
</div>
