<script lang="ts">
    import { VList } from "virtua/svelte";
    import X from "@lucide/svelte/icons/x";
    import ListPlus from "@lucide/svelte/icons/list-plus";
    import Play from "@lucide/svelte/icons/play";
    import Loader2 from "@lucide/svelte/icons/loader-2";
    import { fade } from "svelte/transition";
    import { player } from "$lib/stores/player.svelte";
    import { api } from "$lib/api";
    import { modal } from "$lib/modal";
    import { getArtistNames } from "$lib/types";
    import Artwork from "./Artwork.svelte";
    import CreatePlaylistForm from "./CreatePlaylistForm.svelte";

    let { isOpen, onClose }: { isOpen: boolean; onClose: () => void } =
        $props();

    function formatTime(seconds?: number): string {
        if (!seconds) return "0:00";
        const mins = Math.floor(seconds / 60);
        const secs = Math.floor(seconds % 60);
        return `${mins}:${secs.toString().padStart(2, "0")}`;
    }

    let saving = $state(false);

    const upcoming = $derived(player.upcoming);
    const queueSongIds = $derived(
        player.queue.slice(player.queueIndex).map((e) => e.song.id),
    );
</script>

{#if isOpen}
    <button
        transition:fade={{ duration: 280 }}
        class="fixed inset-0 bg-black/50 z-40 backdrop-blur-sm"
        onclick={onClose}
        aria-label="Close queue"
        tabindex="-1"
    ></button>
{/if}

<div
    role="dialog"
    aria-modal="true"
    aria-labelledby="queue-title"
    {@attach isOpen && modal(onClose)}
    class="fixed right-0 top-0 h-full w-full md:w-96 bg-zinc-950 border-l border-zinc-800 z-50 flex flex-col slide-panel {isOpen
        ? 'translate-x-0'
        : 'translate-x-full slide-closed'}"
>
    <div
        class="h-16 border-b border-zinc-800 flex items-center justify-between px-6"
    >
        <h2 id="queue-title" class="text-lg font-semibold">Now Playing</h2>
        <div class="flex items-center gap-1">
            <button
                onclick={() => (saving = !saving)}
                disabled={queueSongIds.length === 0}
                aria-label="Save queue as playlist"
                aria-expanded={saving}
                title="Save queue as playlist"
                class="p-2 hover:bg-zinc-800 rounded-lg transition-colors disabled:opacity-50 disabled:hover:bg-transparent"
            >
                <ListPlus size={20} />
            </button>
            <button
                onclick={onClose}
                aria-label="Close queue"
                class="p-2 hover:bg-zinc-800 rounded-lg transition-colors"
            >
                <X size={20} />
            </button>
        </div>
    </div>

    {#if isOpen}
        {#if saving && queueSongIds.length > 0}
            <div class="px-6 py-4 border-b border-zinc-800">
                <CreatePlaylistForm
                    songIds={queueSongIds}
                    oncreated={() => (saving = false)}
                />
            </div>
        {/if}
        {#if player.currentSong}
            <div class="p-6 border-b border-zinc-800">
                <Artwork
                    src={api.getArtworkUrl(player.currentSong.id)}
                    class="w-full aspect-square rounded-lg mb-4 shadow-lg shadow-black/40"
                />
                <h3 class="font-bold text-xl mb-1">{player.currentSong.title}</h3>
                <p class="text-zinc-400">{getArtistNames(player.currentSong)}</p>
            </div>
        {/if}

        <div class="flex-1 flex flex-col min-h-0">
            <div class="px-6 py-3 border-b border-zinc-800 flex items-center justify-between">
                <h3
                    class="text-sm font-semibold text-zinc-400 uppercase tracking-wider"
                >
                    Up Next ({upcoming.length})
                </h3>
                {#if upcoming.length > 0}
                    <button
                        onclick={player.clearQueue}
                        class="px-3 py-1 rounded-full text-sm text-zinc-400 hover:text-zinc-100 hover:bg-zinc-800"
                    >
                        Clear
                    </button>
                {/if}
            </div>
            {#if player.radioLoading}
                <div role="status" class="flex items-center justify-center gap-2 py-8 text-zinc-400">
                    <Loader2 size={16} class="animate-spin" />
                    <span class="text-sm">Loading radio...</span>
                </div>
            {:else if upcoming.length > 0}
                <div class="flex-1 min-h-0 pb-4">
                <VList data={upcoming} style="height: 100%;" getKey={(entry) => entry.key}>
                    {#snippet children(entry, index)}
                        <div class="queue-item flex items-center mx-3 rounded-lg hover:bg-zinc-900 group">
                            <button
                                onclick={() => player.jumpTo(entry.key)}
                                class="flex-1 min-w-0 flex items-center gap-3 p-3 rounded-lg cursor-pointer text-left"
                            >
                                <div
                                    class="text-sm text-zinc-500 w-6 text-center group-hover:hidden"
                                >
                                    {index + 1}
                                </div>
                                <div
                                    class="hidden group-hover:flex w-6 h-6 items-center justify-center"
                                >
                                    <Play size={14} class="text-emerald-400" />
                                </div>
                                <Artwork
                                    src={api.getArtworkUrl(entry.song.id)}
                                    class="w-12 h-12 rounded"
                                />
                                <div class="flex-1 min-w-0">
                                    <h4 class="text-sm font-medium truncate">
                                        {entry.song.title}
                                    </h4>
                                    <p class="text-xs text-zinc-400 truncate">
                                        {getArtistNames(entry.song)}
                                    </p>
                                </div>
                                <div class="text-xs text-zinc-500">
                                    {formatTime(entry.song.duration)}
                                </div>
                            </button>
                            <button
                                onclick={() => player.removeFromQueue(entry.key)}
                                aria-label="Remove {entry.song.title} from queue"
                                class="remove p-2 mr-2 rounded-full text-zinc-400 hover:text-zinc-100 hover:bg-zinc-800"
                            >
                                <X size={16} />
                            </button>
                        </div>
                    {/snippet}
                </VList>
                </div>
            {:else}
                <p class="text-center text-zinc-500 py-8 text-sm">
                    Queue is empty
                </p>
            {/if}
        </div>
    {/if}
</div>

<style>
    @media (hover: hover) {
        .queue-item .remove {
            opacity: 0;
        }
        .queue-item:hover .remove,
        .queue-item .remove:focus-visible {
            opacity: 1;
        }
    }
</style>
