<script lang="ts">
    import { countLabel } from "$lib/types";
    import Shuffle from "@lucide/svelte/icons/shuffle";
    import LoaderCircle from "@lucide/svelte/icons/loader-circle";
    import { api } from "$lib/api";
    import { browse } from "$lib/stores/browse.svelte";
    import { player } from "$lib/stores/player.svelte";
    import { selectable } from "$lib/stores/selection.svelte";
    import { toast } from "$lib/stores/toast.svelte";
    import TrackRow from "$lib/components/TrackRow.svelte";
    import InfiniteList from "$lib/components/InfiniteList.svelte";
    import PagedView from "$lib/components/PagedView.svelte";
    import BrowseToolbar from "$lib/components/BrowseToolbar.svelte";
    import SelectButton from "$lib/components/SelectButton.svelte";
    import type { PageData } from "./$types";

    const SHUFFLE_SIZE = 200;

    let { data }: { data: PageData } = $props();

    let shuffling = $state(false);

    const songs = $derived(data.songs);

    selectable(() => songs.items);

    async function shuffleLibrary() {
        shuffling = true;
        try {
            const page = await api.browseSongs({ sort: "random", order: "asc", q: data.query.q }, SHUFFLE_SIZE);
            if (page.items.length > 0) player.playShuffled(page.items);
        } catch {
            toast.error("Failed to shuffle library");
        } finally {
            shuffling = false;
        }
    }
</script>

<div class="flex-1 min-h-0 flex flex-col gap-4 p-4 md:p-6">
    <div class="flex items-center justify-between gap-4">
        <div>
            <h2 class="text-2xl md:text-3xl font-bold mb-1">Your Library</h2>
            <p class="text-zinc-400 text-sm md:text-base min-h-[1.5em]">
                {#if songs.total !== null}
                    {countLabel(songs.total, "song")}{data.query.q ? " matching" : ""}
                {/if}
            </p>
        </div>
        <div class="flex items-center gap-1">
            <SelectButton disabled={songs.items.length === 0} />
            <button
                onclick={shuffleLibrary}
                disabled={shuffling || songs.total === 0}
                aria-label="Shuffle library"
                class="px-3 md:px-4 py-2 bg-emerald-500 hover:bg-emerald-600 text-black font-semibold rounded-full flex items-center gap-2 disabled:opacity-50"
            >
                {#if shuffling}
                    <LoaderCircle size={18} class="animate-spin" />
                {:else}
                    <Shuffle size={18} />
                {/if}
                <span class="hidden md:inline">Shuffle</span>
            </button>
        </div>
    </div>

    <BrowseToolbar browser={browse.songs} query={data.query} noun="songs" />

    <PagedView pager={songs} noun="songs">
        <div class="h-full -mx-2 md:mx-0">
            <InfiniteList items={songs.items} getKey={(song) => song.id} onend={songs.more}>
                {#snippet children(song, index)}
                    <TrackRow {song} {index} songs={songs.items} />
                {/snippet}
            </InfiniteList>
        </div>
        {#snippet empty()}
            {#if data.query.q}
                <p>No songs match "{data.query.q}"</p>
            {:else}
                <p>No songs in library</p>
            {/if}
        {/snippet}
    </PagedView>
</div>
