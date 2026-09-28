<script lang="ts">
    import type { Component } from "svelte";
    import ListPlus from "@lucide/svelte/icons/list-plus";
    import ListStart from "@lucide/svelte/icons/list-start";
    import Radio from "@lucide/svelte/icons/radio";
    import Heart from "@lucide/svelte/icons/heart";
    import HeartOff from "@lucide/svelte/icons/heart-off";
    import Plus from "@lucide/svelte/icons/plus";
    import Minus from "@lucide/svelte/icons/minus";
    import ChevronRight from "@lucide/svelte/icons/chevron-right";
    import Disc3 from "@lucide/svelte/icons/disc-3";
    import SquareCheck from "@lucide/svelte/icons/square-check";
    import Share2 from "@lucide/svelte/icons/share-2";
    import { scale, fly } from "svelte/transition";
    import { cubicOut } from "svelte/easing";
    import { goto } from "$app/navigation";
    import { contextMenu } from "$lib/stores/contextMenu.svelte";
    import { settings } from "$lib/stores/settings.svelte";
    import { player } from "$lib/stores/player.svelte";
    import { favorites } from "$lib/stores/favorites.svelte";
    import { playlists } from "$lib/stores/playlists.svelte";
    import { selection } from "$lib/stores/selection.svelte";
    import { toast } from "$lib/stores/toast.svelte";
    import { share, songPath } from "$lib/share";
    import PlaylistPicker from "./PlaylistPicker.svelte";

    const EDGE = 8;
    const SUBMENU_WIDTH = 240;
    const SUBMENU_GAP = 4;

    let showPlaylistSubmenu = $state(false);
    let menuEl = $state<HTMLElement | null>(null);
    let menuWidth = $state(0);
    let menuHeight = $state(0);
    let innerWidth = $state(0);
    let innerHeight = $state(0);
    let submenuRow = $state<HTMLElement | null>(null);
    let submenuHeight = $state(0);
    let opener: HTMLElement | null = null;

    const left = $derived(
        Math.max(EDGE, Math.min(contextMenu.position.x, innerWidth - menuWidth - EDGE)),
    );
    const top = $derived(
        Math.max(EDGE, Math.min(contextMenu.position.y, innerHeight - menuHeight - EDGE)),
    );

    // Phones are too narrow for a flyout beside the menu, so the playlist
    // list opens inside it instead.
    const submenuPlacement = $derived.by(() => {
        const flyout = SUBMENU_WIDTH + SUBMENU_GAP;
        if (left + menuWidth + flyout <= innerWidth - EDGE) return "right";
        if (left - flyout >= EDGE) return "left";
        return "inline";
    });

    const submenuTop = $derived.by(() => {
        if (!menuEl || !submenuRow) return 0;
        const rowTop = top + menuEl.clientTop + submenuRow.offsetTop;
        return Math.min(0, innerHeight - EDGE - rowTop - submenuHeight);
    });

    const isFavorite = $derived(
        contextMenu.song ? favorites.isFavorite(contextMenu.song.id) : false,
    );

    async function handleSelect(id: string) {
        const song = contextMenu.song;
        const playlistId = contextMenu.playlistId;
        close();

        if (!song) return;

        switch (id) {
            case "play-next":
                player.playNext(song);
                toast.success("Playing next");
                break;
            case "add-to-queue":
                player.addToQueue(song);
                toast.success("Added to queue");
                break;
            case "start-radio":
                player.startRadio(song);
                break;
            case "favorite": {
                const wanted = !favorites.isFavorite(song.id);
                if (await favorites.toggle(song.id)) {
                    toast.success(wanted ? "Added to favorites" : "Removed from favorites");
                } else {
                    toast.error("Failed to update favorites");
                }
                break;
            }
            case "go-to-album":
                goto(`/albums/${song.album_id}`);
                break;
            case "share":
                share(song.title, songPath(song));
                break;
            case "select":
                selection.toggle(song.id);
                break;
            case "remove-from-playlist":
                if (!playlistId) break;
                try {
                    await playlists.removeSongs(playlistId, [song.id]);
                    toast.success("Removed from playlist");
                } catch {
                    toast.error("Failed to remove from playlist");
                }
                break;
        }
    }

    function close() {
        contextMenu.close();
        showPlaylistSubmenu = false;
    }

    function openPlaylistSubmenu() {
        showPlaylistSubmenu = true;
    }

    function handleWindowClick(e: MouseEvent) {
        if (contextMenu.isOpen && !(menuEl && e.composedPath().includes(menuEl))) close();
    }

    function handleWindowKeydown(e: KeyboardEvent) {
        if (e.key !== "Escape" || !contextMenu.isOpen) return;
        close();
        opener?.focus();
    }

    $effect(() => {
        if (!contextMenu.isOpen) {
            showPlaylistSubmenu = false;
        }
    });

    $effect(() => {
        if (!menuEl) return;
        opener = document.activeElement instanceof HTMLElement ? document.activeElement : null;
        menuEl.querySelector<HTMLElement>('[role="menuitem"]')?.focus();
    });
</script>

<svelte:window
    onclick={handleWindowClick}
    onkeydown={handleWindowKeydown}
    bind:innerWidth
    bind:innerHeight
/>

{#snippet item(label: string, Icon: Component, id: string, danger = false)}
    <button
        onclick={() => handleSelect(id)}
        class="flex items-center gap-3 w-full px-4 py-2 text-sm text-left hover:bg-zinc-700 focus-visible:bg-zinc-700 focus-visible:outline-none transition-colors {danger
            ? 'text-red-400'
            : ''}"
        role="menuitem"
    >
        <Icon size={16} />
        {label}
    </button>
{/snippet}

{#if contextMenu.isOpen && contextMenu.song}
    <div
        bind:this={menuEl}
        bind:offsetWidth={menuWidth}
        bind:offsetHeight={menuHeight}
        in:scale={{ duration: 160, start: 0.94, opacity: 0, easing: cubicOut }}
        class="fixed bg-zinc-800 border border-zinc-700 rounded-lg shadow-2xl shadow-black/40 py-1 min-w-[200px] max-w-[calc(100vw-16px)] origin-top-left"
        style="left: {left}px; top: {top}px; z-index: 99999;"
        oncontextmenu={(e) => { e.preventDefault(); e.stopPropagation(); }}
        role="menu"
        tabindex="-1"
    >
        {@render item("Play Next", ListStart, "play-next")}
        {@render item("Add to Queue", ListPlus, "add-to-queue")}
        {#if settings.radioEnabled}
            {@render item("Start Radio", Radio, "start-radio")}
        {/if}
        {#if isFavorite}
            {@render item("Remove from Favorites", HeartOff, "favorite")}
        {:else}
            {@render item("Add to Favorites", Heart, "favorite")}
        {/if}
        {@render item("Go to Album", Disc3, "go-to-album")}
        {@render item("Share", Share2, "share")}
        {#if selection.inScope(contextMenu.song.id)}
            {@render item(selection.has(contextMenu.song.id) ? "Deselect" : "Select", SquareCheck, "select")}
        {/if}

        <div
            bind:this={submenuRow}
            class="relative"
            onmouseenter={openPlaylistSubmenu}
            onmouseleave={(e) =>
                submenuPlacement !== "inline" &&
                !e.currentTarget.contains(document.activeElement) &&
                (showPlaylistSubmenu = false)}
            role="none"
        >
            <button
                onclick={openPlaylistSubmenu}
                aria-haspopup="menu"
                aria-expanded={showPlaylistSubmenu}
                class="flex items-center justify-between gap-3 w-full px-4 py-2 text-sm text-left hover:bg-zinc-700 focus-visible:bg-zinc-700 focus-visible:outline-none transition-colors"
                role="menuitem"
            >
                <span class="flex items-center gap-3">
                    <Plus size={16} />
                    Add to Playlist
                </span>
                <ChevronRight
                    size={14}
                    class="text-zinc-400 transition-transform {submenuPlacement === 'inline' && showPlaylistSubmenu
                        ? 'rotate-90'
                        : ''}"
                />
            </button>

            {#if showPlaylistSubmenu}
                <div
                    bind:offsetHeight={submenuHeight}
                    in:fly={{
                        x: submenuPlacement === "right" ? -8 : submenuPlacement === "left" ? 8 : 0,
                        y: submenuPlacement === "inline" ? -4 : 0,
                        duration: 160,
                        easing: cubicOut,
                    }}
                    class="py-1 overflow-y-auto {submenuPlacement === 'inline'
                        ? 'max-h-48 border-y border-zinc-700 bg-zinc-900/40'
                        : 'absolute bg-zinc-800 border border-zinc-700 rounded-lg shadow-2xl shadow-black/40 max-h-64'}"
                    class:left-full={submenuPlacement === "right"}
                    class:right-full={submenuPlacement === "left"}
                    style:top={submenuPlacement === "inline" ? undefined : `${submenuTop}px`}
                    style:width={submenuPlacement === "inline" ? undefined : `${SUBMENU_WIDTH}px`}
                    style:margin-left={submenuPlacement === "right" ? `${SUBMENU_GAP}px` : undefined}
                    style:margin-right={submenuPlacement === "left" ? `${SUBMENU_GAP}px` : undefined}
                >
                    <PlaylistPicker
                        songIds={[contextMenu.song.id]}
                        ondone={close}
                        indent={submenuPlacement === "inline"}
                    />
                </div>
            {/if}
        </div>

        {#if contextMenu.playlistId}
            <div class="border-t border-zinc-700 my-1"></div>
            {@render item("Remove from Playlist", Minus, "remove-from-playlist", true)}
        {/if}
    </div>
{/if}
