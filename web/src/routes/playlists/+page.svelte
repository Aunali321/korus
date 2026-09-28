<script lang="ts">
    import { countLabel } from "$lib/types";
    import type { Playlist } from "$lib/types";
    import Plus from "@lucide/svelte/icons/plus";
    import ListMusic from "@lucide/svelte/icons/list-music";
    import { api } from "$lib/api";
    import { auth } from "$lib/stores/auth.svelte";
    import { playlists } from "$lib/stores/playlists.svelte";
    import Card from "$lib/components/Card.svelte";
    import CardGrid from "$lib/components/CardGrid.svelte";
    import PagedView from "$lib/components/PagedView.svelte";
    import CreatePlaylistForm from "$lib/components/CreatePlaylistForm.svelte";

    let showCreate = $state(false);

    const all = $derived(playlists.all);

    function subtitle(playlist: Playlist): string {
        const count = countLabel(playlist.song_count, "song");
        return auth.owns(playlist.owner.id) ? count : `By ${playlist.owner.username} • ${count}`;
    }
</script>

<div class="flex-1 min-h-0 flex flex-col gap-4 md:gap-6 p-4 md:p-6">
    <div class="flex items-center justify-between">
        <h2 class="text-2xl md:text-3xl font-bold">Playlists</h2>
        <button
            onclick={() => (showCreate = !showCreate)}
            aria-label="New playlist"
            aria-expanded={showCreate}
            title="New playlist"
            class="p-2 hover:bg-zinc-800 rounded-full text-zinc-400 hover:text-zinc-100"
        >
            <Plus size={24} />
        </button>
    </div>

    {#if showCreate}
        <CreatePlaylistForm oncreated={() => (showCreate = false)} />
    {/if}

    <PagedView pager={all} noun="playlists">
        <CardGrid items={all.items} getKey={(playlist) => playlist.id} onend={all.more}>
            {#snippet children(playlist)}
                <Card
                    title={playlist.name}
                    subtitle={subtitle(playlist)}
                    image={api.getPlaylistArtworkUrl(playlist)}
                    icon={ListMusic}
                    href="/playlists/{playlist.id}"
                />
            {/snippet}
        </CardGrid>
        {#snippet empty()}
            <p>No playlists yet</p>
            <p class="text-sm mt-1">Create one to get started</p>
        {/snippet}
    </PagedView>
</div>
