<script lang="ts">
    import Play from "@lucide/svelte/icons/play";
    import Heart from "@lucide/svelte/icons/heart";
    import MoreHorizontal from "@lucide/svelte/icons/more-horizontal";
    import Check from "@lucide/svelte/icons/check";
    import type { Song } from "$lib/types";
    import { player } from "$lib/stores/player.svelte";
    import { favorites } from "$lib/stores/favorites.svelte";
    import { settings } from "$lib/stores/settings.svelte";
    import { contextMenu } from "$lib/stores/contextMenu.svelte";
    import { selection } from "$lib/stores/selection.svelte";
    import { api } from "$lib/api";
    import { goto } from "$app/navigation";
    import Artwork from "./Artwork.svelte";

    let {
        song,
        index,
        songs,
        showAlbum = true,
        compact = false,
        playlistId,
        spotlight = false,
        onPlay,
    }: {
        song: Song;
        index?: number;
        songs?: Song[];
        showAlbum?: boolean;
        compact?: boolean;
        playlistId?: number;
        spotlight?: boolean;
        onPlay?: () => void;
    } = $props();

    const LONG_PRESS_MS = 500;
    const LONG_PRESS_SLOP = 10;
    const SPOTLIGHT_MS = 2400;

    let spotlit = $state(false);

    let press: { x: number; y: number; timer: ReturnType<typeof setTimeout> } | null = null;
    let longPressed = false;

    $effect(() => {
        favorites.load();
    });

    const isFavorited = $derived(favorites.isFavorite(song.id));
    const isPlaying = $derived(player.currentSong?.id === song.id);
    const isSelected = $derived(selection.has(song.id));

    function formatDuration(seconds = 0): string {
        const mins = Math.floor(seconds / 60);
        const secs = Math.floor(seconds % 60);
        return `${mins}:${secs.toString().padStart(2, "0")}`;
    }

    function handlePlay() {
        if (onPlay) {
            onPlay();
        } else if (songs && index !== undefined) {
            player.playQueue(songs, index);
        } else if (settings.radioEnabled) {
            player.startRadio(song);
        } else {
            player.play(song);
        }
    }

    function pick(e: MouseEvent | KeyboardEvent) {
        if (e.shiftKey) selection.extend(song.id);
        else selection.toggle(song.id);
    }

    // A click or Enter plays the track, or picks it while selecting or with
    // a selection modifier held.
    function activate(e: MouseEvent | KeyboardEvent) {
        if (selection.active || e.shiftKey || e.ctrlKey || e.metaKey) pick(e);
        else handlePlay();
    }

    function handleClick(e: MouseEvent) {
        if (longPressed) {
            longPressed = false;
            return;
        }
        activate(e);
    }

    function handleKeydown(e: KeyboardEvent) {
        if (e.target !== e.currentTarget || (e.key !== "Enter" && e.key !== " ")) return;
        e.preventDefault();
        activate(e);
    }

    function handleCheckbox(e: MouseEvent) {
        e.stopPropagation();
        pick(e);
    }

    function handlePointerDown(e: PointerEvent) {
        longPressed = false;
        cancelPress();
        if (e.pointerType !== "touch") return;
        press = {
            x: e.clientX,
            y: e.clientY,
            timer: setTimeout(() => {
                press = null;
                longPressed = true;
                selection.toggle(song.id);
            }, LONG_PRESS_MS),
        };
    }

    function handlePointerMove(e: PointerEvent) {
        if (press && Math.hypot(e.clientX - press.x, e.clientY - press.y) > LONG_PRESS_SLOP) cancelPress();
    }

    function cancelPress() {
        if (press) clearTimeout(press.timer);
        press = null;
    }

    async function handleFavorite(e: MouseEvent) {
        e.stopPropagation();
        await favorites.toggle(song.id);
    }

    // A shared link names this track: bring it into view and mark it for a
    // moment. The mark is a plain class, so reduced motion still shows it.
    function bringIntoView(node: HTMLElement) {
        const reduce = matchMedia("(prefers-reduced-motion: reduce)").matches;
        node.scrollIntoView({ block: "center", behavior: reduce ? "auto" : "smooth" });
        spotlit = true;
        const timer = setTimeout(() => (spotlit = false), SPOTLIGHT_MS);
        return () => clearTimeout(timer);
    }

    function handleMenuClick(e: MouseEvent) {
        e.stopPropagation();
        const rect = (e.currentTarget as HTMLElement).getBoundingClientRect();
        contextMenu.open(song, rect.left, rect.bottom + 4, playlistId);
    }

    function handleContextMenu(e: MouseEvent) {
        e.preventDefault();
        e.stopPropagation();
        // On touch the same hold is the long press that selects.
        if (press || longPressed) return;
        contextMenu.open(song, e.clientX, e.clientY, playlistId);
    }
</script>

<div
    class="track-row flex items-center gap-2 md:gap-4 p-2 md:p-3 rounded-lg group"
    class:is-playing={isPlaying}
    class:is-selected={isSelected}
    class:is-spotlit={spotlit}
    {@attach spotlight && bringIntoView}
>
    {#if selection.active}
        <div class="w-5 md:w-6 shrink-0 flex items-center justify-center">
            <button
                role="checkbox"
                aria-checked={isSelected}
                onclick={handleCheckbox}
                aria-label="Select {song.title}"
                class="w-4 h-4 rounded border flex items-center justify-center {isSelected
                    ? 'bg-emerald-500 border-emerald-500 text-black'
                    : 'border-zinc-500 hover:border-zinc-300'}"
            >
                {#if isSelected}<Check size={12} strokeWidth={3} />{/if}
            </button>
        </div>
    {:else if index !== undefined}
        <div class="w-5 md:w-6 text-center shrink-0 relative h-5 md:h-6 flex items-center justify-center">
            <span class="num text-xs md:text-sm text-zinc-500 {isPlaying ? 'text-emerald-400' : ''}">{index + 1}</span>
            <button
                onclick={handlePlay}
                aria-label="Play {song.title}"
                class="play-icon absolute inset-0 flex items-center justify-center"
            >
                <Play size={14} class="text-emerald-400" />
            </button>
        </div>
    {/if}

    <div
        onclick={handleClick}
        onkeydown={handleKeydown}
        oncontextmenu={handleContextMenu}
        onpointerdown={handlePointerDown}
        onpointermove={handlePointerMove}
        onpointerup={cancelPress}
        onpointercancel={cancelPress}
        class="row-main flex-1 min-w-0 flex items-center gap-2 md:gap-4 text-left cursor-pointer rounded focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-emerald-500"
        role="button"
        tabindex="0"
    >
        {#if !compact}
            <Artwork src={api.getArtworkUrl(song.id)} class="w-10 h-10 md:w-12 md:h-12 rounded" />
        {/if}

        <div class="flex-1 min-w-0">
            <h4 class="font-medium truncate text-sm md:text-base {isPlaying ? 'text-emerald-400' : ''}">
                {song.title}
            </h4>
            <p class="text-xs md:text-sm text-zinc-400 truncate">
                {#if song.artists && song.artists.length > 0}
                    {#each song.artists as artist, i}
                        <a
                            href="/artists/{artist.id}"
                            onclick={(e) => { e.stopPropagation(); e.preventDefault(); goto(`/artists/${artist.id}`); }}
                            class="hover:underline hover:text-zinc-300"
                        >{artist.name}</a>{#if i < song.artists.length - 1}, {/if}
                    {/each}
                {:else}
                    Unknown Artist
                {/if}
                {#if showAlbum && song.album}
                    <span class="hidden md:inline text-zinc-500"> - {song.album.title}</span>
                {/if}
            </p>
        </div>

        <div class="text-xs md:text-sm text-zinc-500 shrink-0">{formatDuration(song.duration)}</div>
    </div>

    <button
        onclick={handleFavorite}
        aria-label="Favorite {song.title}"
        aria-pressed={isFavorited}
        class="row-action favorite p-1.5 md:p-2 hover:bg-zinc-800 rounded-full"
        class:is-set={isFavorited}
    >
        <Heart size={16} class="md:w-[18px] md:h-[18px] {isFavorited ? 'fill-red-500 text-red-500' : ''}" />
    </button>

    <button
        onclick={handleMenuClick}
        aria-label="More options for {song.title}"
        aria-haspopup="menu"
        class="row-action p-1.5 md:p-2 hover:bg-zinc-800 rounded-full text-zinc-400 hover:text-zinc-100"
    >
        <MoreHorizontal size={16} class="md:w-[18px] md:h-[18px]" />
    </button>

    {#if index === undefined && !selection.active}
        <button
            onclick={handlePlay}
            aria-label="Play {song.title}"
            class="row-fab hidden md:flex w-8 h-8 md:w-10 md:h-10 bg-emerald-500 rounded-full items-center justify-center text-black shadow-[0_8px_20px_-8px_rgba(16,185,129,0.6)]"
        >
            <Play size={14} fill="currentColor" class="ml-0.5 md:w-4 md:h-4" />
        </button>
    {/if}
</div>

<style>
    .track-row {
        transition:
            background-color var(--dur-base) var(--ease-soft),
            box-shadow var(--dur-overlay) var(--ease-soft);
    }
    .track-row:hover {
        background-color: rgb(24 24 27);
    }
    .track-row.is-playing {
        background-color: rgba(24, 24, 27, 0.7);
    }
    .track-row.is-selected {
        background-color: rgba(16, 185, 129, 0.12);
    }
    .track-row.is-selected:hover {
        background-color: rgba(16, 185, 129, 0.18);
    }
    .track-row.is-spotlit {
        background-color: rgba(16, 185, 129, 0.2);
        box-shadow: inset 0 0 0 1px rgba(52, 211, 153, 0.6);
    }
    .track-row .num,
    .track-row .play-icon {
        transition: opacity 140ms var(--ease-soft);
    }
    .track-row .play-icon {
        opacity: 0;
    }
    .track-row:hover .num {
        opacity: 0;
    }
    .track-row:hover .play-icon,
    .track-row .play-icon:focus-visible {
        opacity: 1;
    }
    .track-row:has(.play-icon:focus-visible) .num {
        opacity: 0;
    }
    /* Without hover nothing could reveal these, so the more button stays
       visible and an unset heart is left to the more menu. */
    @media (hover: none) {
        .favorite:not(.is-set) {
            display: none;
        }
        /* A long press selects the row, so it must not start a text
           selection or the system callout. */
        .row-main {
            user-select: none;
            -webkit-user-select: none;
            -webkit-touch-callout: none;
        }
    }
    @media (hover: hover) {
        .row-action:not(.is-set) {
            opacity: 0;
        }
        .track-row:hover .row-action,
        .row-action:focus-visible {
            opacity: 1;
        }
    }
    .row-fab {
        opacity: 0;
        transition: opacity 200ms var(--ease-out-expo);
    }
    .track-row:hover .row-fab {
        opacity: 1;
    }
</style>
