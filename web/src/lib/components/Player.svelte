<script lang="ts">
    import Play from "@lucide/svelte/icons/play";
    import Pause from "@lucide/svelte/icons/pause";
    import SkipBack from "@lucide/svelte/icons/skip-back";
    import SkipForward from "@lucide/svelte/icons/skip-forward";
    import Shuffle from "@lucide/svelte/icons/shuffle";
    import Repeat from "@lucide/svelte/icons/repeat";
    import Repeat1 from "@lucide/svelte/icons/repeat-1";
    import Volume2 from "@lucide/svelte/icons/volume-2";
    import VolumeX from "@lucide/svelte/icons/volume-x";
    import Heart from "@lucide/svelte/icons/heart";
    import ListMusic from "@lucide/svelte/icons/list-music";
    import MessageSquareQuote from "@lucide/svelte/icons/message-square-quote";
    import MoreHorizontal from "@lucide/svelte/icons/more-horizontal";
    import { player } from "$lib/stores/player.svelte";
    import { favorites } from "$lib/stores/favorites.svelte";
    import { contextMenu } from "$lib/stores/contextMenu.svelte";
    import { api } from "$lib/api";
    import { getArtistNames } from "$lib/types";
    import Artwork from "./Artwork.svelte";

    let { onToggleQueue, onToggleLyrics }: { onToggleQueue: () => void; onToggleLyrics: () => void } = $props();

    let isSeeking = $state(false);
    let seekValue = $state(0);

    $effect(() => {
        favorites.load();
    });

    const isFavorited = $derived(player.currentSong ? favorites.isFavorite(player.currentSong.id) : false);

    async function handleFavorite() {
        if (!player.currentSong) return;
        await favorites.toggle(player.currentSong.id);
    }

    function formatTime(seconds: number): string {
        if (!seconds || !isFinite(seconds)) return "0:00";
        const mins = Math.floor(seconds / 60);
        const secs = Math.floor(seconds % 60);
        return `${mins}:${secs.toString().padStart(2, "0")}`;
    }

    function handleSeekStart() {
        isSeeking = true;
        seekValue = player.progress;
    }

    function handleSeekInput(e: Event) {
        const target = e.target as HTMLInputElement;
        seekValue = parseFloat(target.value);
    }

    function handleSeekEnd(e: Event) {
        const target = e.target as HTMLInputElement;
        player.seek(parseFloat(target.value));
        isSeeking = false;
    }

    function handleVolume(e: Event) {
        const target = e.target as HTMLInputElement;
        player.setVolume(parseFloat(target.value));
    }

    const repeatLabel = $derived(
        player.repeat === "one" ? "Repeat one" : player.repeat === "all" ? "Repeat all" : "Repeat off",
    );

    function openMenu(e: MouseEvent) {
        if (!player.currentSong) return;
        e.stopPropagation();
        const rect = (e.currentTarget as HTMLElement).getBoundingClientRect();
        contextMenu.open(player.currentSong, rect.left, rect.top);
    }

    const displayProgress = $derived(isSeeking ? seekValue : player.progress);
    const progressPercent = $derived(player.duration ? (displayProgress / player.duration) * 100 : 0);
    const volumePercent = $derived(player.volume * 100);
</script>

<div
    class="bg-zinc-950 border-t border-zinc-800 z-40 shrink-0 fixed bottom-0 left-0 right-0 md:relative"
>
    {#if player.currentSong}
        <!-- Mobile Layout (two rows) -->
        <div class="md:hidden min-h-[100px]">
            <!-- Progress bar at top (thin, full width) -->
            <div class="h-1 bg-zinc-800 relative">
                <div
                    class="absolute inset-y-0 left-0 bg-gradient-to-r from-emerald-500 to-emerald-400 progress-fill"
                    style="width: {progressPercent}%"
                ></div>
                <input
                    type="range"
                    min="0"
                    max={player.duration || 100}
                    value={displayProgress}
                    onmousedown={handleSeekStart}
                    ontouchstart={handleSeekStart}
                    oninput={handleSeekInput}
                    onchange={handleSeekEnd}
                    aria-label="Seek"
                    aria-valuetext="{formatTime(displayProgress)} of {formatTime(player.duration)}"
                    class="absolute inset-0 w-full opacity-0 cursor-pointer"
                />
            </div>
            
            <!-- Row 1: Cover, title, artist -->
            <div class="flex items-center gap-3 px-3 pt-2 pb-1">
                <Artwork src={api.getArtworkUrl(player.currentSong.id)} class="w-10 h-10 rounded" />
                <div class="flex-1 min-w-0">
                    <h4 class="font-medium text-sm truncate">
                        <a href="/albums/{player.currentSong.album_id}" title="Go to album" class="hover:underline">
                            {player.currentSong.title}
                        </a>
                    </h4>
                    <p class="text-xs text-zinc-400 truncate">
                        {getArtistNames(player.currentSong)}
                    </p>
                </div>
                <button
                    onclick={handleFavorite}
                    class="p-1.5 shrink-0 heart-btn"
                    aria-label="Favorite"
                    aria-pressed={isFavorited}
                >
                    <Heart size={18} class={isFavorited ? 'fill-red-500 text-red-500 heart-pop' : 'text-zinc-400'} />
                </button>
                <button
                    onclick={openMenu}
                    class="p-1.5 shrink-0 text-zinc-400"
                    aria-label="More options"
                    aria-haspopup="menu"
                >
                    <MoreHorizontal size={18} />
                </button>
            </div>

            <!-- Row 2: Controls -->
            <div class="flex items-center justify-between px-3 pb-2">
                <div class="flex items-center gap-1">
                    <button
                        onclick={() => player.toggleShuffle()}
                        aria-label="Shuffle"
                        aria-pressed={player.shuffle}
                        class="p-2 {player.shuffle ? 'text-emerald-400' : 'text-zinc-400'}"
                    >
                        <Shuffle size={18} />
                    </button>
                    <button
                        onclick={() => player.toggleRepeat()}
                        aria-label={repeatLabel}
                        class="p-2 {player.repeat !== 'off' ? 'text-emerald-400' : 'text-zinc-400'}"
                    >
                        {#if player.repeat === "one"}
                            <Repeat1 size={18} />
                        {:else}
                            <Repeat size={18} />
                        {/if}
                    </button>
                </div>

                <div class="flex items-center gap-2">
                    <button
                        onclick={() => player.prev()}
                        aria-label="Previous"
                        class="p-2 text-zinc-400"
                    >
                        <SkipBack size={20} />
                    </button>
                    <button
                        onclick={() => player.toggle()}
                        class="w-10 h-10 bg-white text-black rounded-full flex items-center justify-center play-btn"
                        aria-label={player.isPlaying ? 'Pause' : 'Play'}
                    >
                        {#if player.isPlaying}
                            <Pause size={20} fill="currentColor" />
                        {:else}
                            <Play size={20} fill="currentColor" class="ml-0.5" />
                        {/if}
                    </button>
                    <button
                        onclick={() => player.next()}
                        aria-label="Next"
                        class="p-2 text-zinc-400"
                    >
                        <SkipForward size={20} />
                    </button>
                </div>

                <div class="flex items-center gap-1">
                    <button
                        onclick={onToggleQueue}
                        aria-label="Queue"
                        class="p-2 text-zinc-400"
                    >
                        <ListMusic size={18} />
                    </button>
                    <button
                        onclick={onToggleLyrics}
                        aria-label="Lyrics"
                        class="p-2 text-zinc-400"
                    >
                        <MessageSquareQuote size={18} />
                    </button>
                </div>
            </div>
        </div>

        <!-- Desktop Layout -->
        <div class="hidden md:flex h-24 items-center px-4 gap-4">
            <div class="flex items-center gap-3 w-80">
                <Artwork src={api.getArtworkUrl(player.currentSong.id)} class="w-14 h-14 rounded-lg shadow-lg shadow-black/40" />
                <div class="flex-1 min-w-0">
                    <h4 class="font-semibold text-sm truncate">
                        <a href="/albums/{player.currentSong.album_id}" title="Go to album" class="hover:underline">
                            {player.currentSong.title}
                        </a>
                    </h4>
                    <p class="text-xs text-zinc-400 truncate">
                        {#if player.currentSong.artists && player.currentSong.artists.length > 0}
                            {#each player.currentSong.artists as artist, i}
                                <a
                                    href="/artists/{artist.id}"
                                    class="hover:text-zinc-100 hover:underline"
                                >{artist.name}</a>{#if i < player.currentSong.artists.length - 1}, {/if}
                            {/each}
                        {:else}
                            Unknown
                        {/if}
                    </p>
                </div>
                <button
                    onclick={handleFavorite}
                    class="p-2 hover:bg-zinc-800 rounded-full heart-btn"
                    aria-label="Favorite"
                    aria-pressed={isFavorited}
                >
                    <Heart size={18} class={isFavorited ? 'fill-red-500 text-red-500 heart-pop' : 'text-zinc-400 hover:text-red-400'} />
                </button>
                <button
                    onclick={openMenu}
                    class="p-2 hover:bg-zinc-800 rounded-full text-zinc-400 hover:text-zinc-100"
                    aria-label="More options"
                    aria-haspopup="menu"
                >
                    <MoreHorizontal size={18} />
                </button>
            </div>

            <div class="flex-1 flex flex-col items-center gap-2">
                <div class="flex items-center gap-4">
                    <button
                        onclick={() => player.toggleShuffle()}
                        aria-label="Shuffle"
                        aria-pressed={player.shuffle}
                        class="p-2 {player.shuffle
                            ? 'text-emerald-400'
                            : 'text-zinc-400 hover:text-zinc-100'}"
                    >
                        <Shuffle size={18} />
                    </button>
                    <button
                        onclick={() => player.prev()}
                        aria-label="Previous"
                        class="p-2 text-zinc-400 hover:text-zinc-100"
                    >
                        <SkipBack size={20} />
                    </button>
                    <button
                        onclick={() => player.toggle()}
                        class="play-btn w-10 h-10 bg-white text-black rounded-full flex items-center justify-center"
                        aria-label={player.isPlaying ? 'Pause' : 'Play'}
                    >
                        {#if player.isPlaying}
                            <Pause size={20} fill="currentColor" />
                        {:else}
                            <Play size={20} fill="currentColor" class="ml-0.5" />
                        {/if}
                    </button>
                    <button
                        onclick={() => player.next()}
                        aria-label="Next"
                        class="p-2 text-zinc-400 hover:text-zinc-100"
                    >
                        <SkipForward size={20} />
                    </button>
                    <button
                        onclick={() => player.toggleRepeat()}
                        aria-label={repeatLabel}
                        class="p-2 {player.repeat !== 'off'
                            ? 'text-emerald-400'
                            : 'text-zinc-400 hover:text-zinc-100'}"
                    >
                        {#if player.repeat === "one"}
                            <Repeat1 size={18} />
                        {:else}
                            <Repeat size={18} />
                        {/if}
                    </button>
                </div>

                <div class="flex items-center gap-2 w-full max-w-2xl">
                    <span class="text-xs text-zinc-400 w-10 text-right"
                        >{formatTime(displayProgress)}</span
                    >
                    <input
                        type="range"
                        min="0"
                        max={player.duration || 100}
                        value={displayProgress}
                        onmousedown={handleSeekStart}
                        ontouchstart={handleSeekStart}
                        oninput={handleSeekInput}
                        onchange={handleSeekEnd}
                        aria-label="Seek"
                        aria-valuetext="{formatTime(displayProgress)} of {formatTime(player.duration)}"
                        class="flex-1 range-progress"
                        style="--progress: {progressPercent}%"
                    />
                    <span class="text-xs text-zinc-400 w-10"
                        >{formatTime(player.duration)}</span
                    >
                </div>
            </div>

            <div class="flex items-center gap-3 w-80 justify-end">
                <button
                    onclick={onToggleLyrics}
                    aria-label="Lyrics"
                    title="Lyrics"
                    class="p-2 text-zinc-400 hover:text-zinc-100 hover:bg-zinc-800 rounded-lg transition-all"
                >
                    <MessageSquareQuote size={20} />
                </button>
                <button
                    onclick={onToggleQueue}
                    aria-label="Queue"
                    title="Queue"
                    class="p-2 text-zinc-400 hover:text-zinc-100 hover:bg-zinc-800 rounded-lg transition-all"
                >
                    <ListMusic size={20} />
                </button>
                <div class="flex items-center gap-2">
                    <button
                        onclick={() => player.toggleMute()}
                        aria-label={player.volume === 0 ? "Unmute" : "Mute"}
                    >
                        {#if player.volume === 0}
                            <VolumeX size={20} class="text-zinc-400" />
                        {:else}
                            <Volume2 size={20} class="text-zinc-400" />
                        {/if}
                    </button>
                    <input
                        type="range"
                        min="0"
                        max="1"
                        step="0.01"
                        value={player.volume}
                        oninput={handleVolume}
                        aria-label="Volume"
                        class="w-24 range-progress"
                        style="--progress: {volumePercent}%"
                    />
                </div>
            </div>
        </div>
    {:else}
        <div
            class="h-24 hidden md:flex items-center justify-center text-zinc-500 text-sm"
        >
            Select a song to play
        </div>
    {/if}
</div>

<style>
    .play-btn {
        transition:
            background-color var(--dur-base) var(--ease-soft),
            box-shadow var(--dur-base) var(--ease-soft);
    }
    .play-btn:hover {
        background-color: rgb(228 228 231);
        box-shadow: 0 6px 18px -8px rgba(255, 255, 255, 0.25);
    }
    @keyframes heart-pop {
        0%   { transform: scale(1); }
        40%  { transform: scale(1.18); }
        100% { transform: scale(1); }
    }
    :global(.heart-pop) {
        animation: heart-pop 280ms var(--ease-out-expo);
    }
</style>
