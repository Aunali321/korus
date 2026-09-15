<script lang="ts">
    import Plus from "@lucide/svelte/icons/plus";
    import { api } from "$lib/api";
    import Card from "$lib/components/Card.svelte";
    import CreatePlaylistForm from "$lib/components/CreatePlaylistForm.svelte";
    import type { PageData } from "./$types";

    let { data }: { data: PageData } = $props();

    let showCreate = $state(false);

    const playlists = $derived(data.playlists);
</script>

<div class="p-6 space-y-6">
    <div class="flex items-center justify-between">
        <h2 class="text-3xl font-bold">Playlists</h2>
        <button
            onclick={() => (showCreate = !showCreate)}
            class="p-2 hover:bg-zinc-800 rounded-full"
        >
            <Plus size={24} class="text-zinc-400 hover:text-zinc-100" />
        </button>
    </div>

    {#if showCreate}
        <CreatePlaylistForm oncreated={() => (showCreate = false)} />
    {/if}

    {#if playlists.length > 0}
        <div class="grid grid-cols-2 md:grid-cols-3 lg:grid-cols-5 gap-4">
            {#each playlists as playlist (playlist.id)}
                <Card
                    title={playlist.name}
                    subtitle="{playlist.song_count || 0} songs"
                    image={playlist.cover_path ? api.getPlaylistCoverUrl(playlist.id) : (playlist.first_song_id ? api.getArtworkUrl(playlist.first_song_id) : undefined)}
                    href="/playlists/{playlist.id}"
                />
            {/each}
        </div>
    {:else}
        <div class="text-center py-12 text-zinc-500">
            <p>No playlists yet</p>
            <p class="text-sm mt-1">Create one to get started</p>
        </div>
    {/if}
</div>
