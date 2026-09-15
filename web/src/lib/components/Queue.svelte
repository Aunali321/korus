<script lang="ts">
    import { VList } from "virtua/svelte";
    import X from "@lucide/svelte/icons/x";
    import ListPlus from "@lucide/svelte/icons/list-plus";
    import Play from "@lucide/svelte/icons/play";
    import Loader2 from "@lucide/svelte/icons/loader-2";
    import { fade } from "svelte/transition";
    import { player } from "$lib/stores/player.svelte";
    import { api } from "$lib/api";
    import CreatePlaylistForm from "./CreatePlaylistForm.svelte";

    let { isOpen, onClose }: { isOpen: boolean; onClose: () => void } =
        $props();

    function formatTime(seconds: number): string {
        if (!seconds) return "0:00";
        const mins = Math.floor(seconds / 60);
        const secs = Math.floor(seconds % 60);
        return `${mins}:${secs.toString().padStart(2, "0")}`;
    }

    let saving = $state(false);

    const upNextTracks = $derived(player.queue.slice(player.queueIndex + 1));
    const queueSongIds = $derived(
        player.queue.slice(player.queueIndex).map((song) => song.id),
    );
</script>

{#if isOpen}
    <button
        transition:fade={{ duration: 280 }}
        class="fixed inset-0 bg-black/50 z-40 backdrop-blur-sm"
        onclick={onClose}
        aria-label="Close queue"
    ></button>
{/if}

<div
    class="fixed right-0 top-0 h-full w-full md:w-96 bg-zinc-950 border-l border-zinc-800 z-50 flex flex-col transform transition-transform duration-[420ms] ease-[cubic-bezier(0.32,0.72,0,1)] will-change-transform {isOpen
        ? 'translate-x-0'
        : 'translate-x-full'}"
>
    <div
        class="h-16 border-b border-zinc-800 flex items-center justify-between px-6"
    >
        <h2 class="text-lg font-semibold">Now Playing</h2>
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
                <img
                    src={api.getArtworkUrl(player.currentSong.id)}
                    alt={player.currentSong.title}
                    class="w-full aspect-square object-cover rounded-lg mb-4 bg-zinc-800 shadow-lg shadow-black/40"
                />
                <h3 class="font-bold text-xl mb-1">{player.currentSong.title}</h3>
                <p class="text-zinc-400">
                    {player.currentSong.artists?.map(a => a.name).join(', ') || "Unknown"}
                </p>
            </div>
        {/if}

        <div class="flex-1 flex flex-col min-h-0">
            <div class="px-6 py-4 border-b border-zinc-800">
                <h3
                    class="text-sm font-semibold text-zinc-400 uppercase tracking-wider"
                >
                    Up Next ({upNextTracks.length})
                </h3>
            </div>
            {#if player.radioLoading}
                <div class="flex items-center justify-center gap-2 py-8 text-zinc-400">
                    <Loader2 size={16} class="animate-spin" />
                    <span class="text-sm">Loading radio...</span>
                </div>
            {:else if upNextTracks.length > 0}
                <div class="flex-1 min-h-0 pb-4">
                <VList data={upNextTracks} style="height: 100%;" getKey={(track) => track.id}>
                    {#snippet children(track, index)}
                        <button
                            onclick={() => player.playQueue(player.queue, player.queueIndex + 1 + index)}
                            class="w-full flex items-center gap-3 p-3 mx-3 rounded-lg hover:bg-zinc-900 group cursor-pointer text-left"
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
                            <img
                                src={api.getArtworkUrl(track.id)}
                                alt={track.title}
                                class="w-12 h-12 rounded object-cover bg-zinc-800"
                            />
                            <div class="flex-1 min-w-0">
                                <h4 class="text-sm font-medium truncate">
                                    {track.title}
                                </h4>
                                <p class="text-xs text-zinc-400 truncate">
                                    {track.artists?.map(a => a.name).join(', ') || "Unknown"}
                                </p>
                            </div>
                            <div class="text-xs text-zinc-500">
                                {formatTime(track.duration)}
                            </div>
                        </button>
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
