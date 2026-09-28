<script lang="ts">
    import Plus from "@lucide/svelte/icons/plus";
    import LoaderCircle from "@lucide/svelte/icons/loader-circle";
    import { untrack } from "svelte";
    import { playlists } from "$lib/stores/playlists.svelte";
    import { toast } from "$lib/stores/toast.svelte";
    import { countLabel, type Playlist } from "$lib/types";
    import CreatePlaylistForm from "./CreatePlaylistForm.svelte";

    let {
        songIds,
        ondone,
        indent = false,
    }: {
        songIds: number[];
        ondone: () => void;
        indent?: boolean;
    } = $props();

    let creating = $state(false);

    const owned = $derived(playlists.owned);

    $effect(() => {
        const pager = owned;
        untrack(pager.more);
    });

    function loadMoreWhenVisible(node: HTMLElement) {
        const observer = new IntersectionObserver(([entry]) => {
            if (entry.isIntersecting) owned.more();
        });
        observer.observe(node);
        return () => observer.disconnect();
    }

    async function add(playlist: Playlist) {
        const ids = songIds;
        ondone();
        try {
            await playlists.addSongs(playlist.id, ids);
            toast.success(
                ids.length === 1
                    ? `Added to ${playlist.name}`
                    : `Added ${countLabel(ids.length, "song")} to ${playlist.name}`,
            );
        } catch {
            toast.error(`Failed to add to ${playlist.name}`);
        }
    }

    const itemClass = $derived(
        `flex items-center gap-3 w-full py-2 text-sm text-left hover:bg-zinc-700 focus-visible:bg-zinc-700 focus-visible:outline-none transition-colors ${indent ? "pl-11 pr-4" : "px-4"}`,
    );
</script>

{#if creating}
    <div class="p-2">
        <CreatePlaylistForm {songIds} oncreated={ondone} />
    </div>
{:else}
    <button onclick={() => (creating = true)} class="{itemClass} text-emerald-400">
        <Plus size={16} class="shrink-0" />
        New playlist
    </button>
{/if}

<div role="menu" aria-label="Your playlists" class="border-t border-zinc-700/60">
    {#each owned.items as playlist (playlist.id)}
        <button onclick={() => add(playlist)} class="{itemClass} truncate" role="menuitem">
            <span class="truncate">{playlist.name}</span>
        </button>
    {/each}

    {#if owned.loading}
        <div role="status" class="flex items-center gap-2 px-4 py-2 text-sm text-zinc-400">
            <LoaderCircle size={14} class="animate-spin" />
            Loading playlists...
        </div>
    {:else if owned.failed}
        <div class="flex items-center justify-between gap-2 px-4 py-2 text-sm text-zinc-400">
            Couldn't load playlists
            <button onclick={owned.retry} class="text-zinc-100 hover:underline">Retry</button>
        </div>
    {:else if owned.done && owned.items.length === 0}
        <div class="px-4 py-2 text-sm text-zinc-400">No playlists yet</div>
    {:else if !owned.done}
        <div {@attach loadMoreWhenVisible} class="h-px"></div>
    {/if}
</div>
