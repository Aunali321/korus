<script lang="ts">
    import type { Component } from "svelte";
    import { fly } from "svelte/transition";
    import { cubicOut } from "svelte/easing";
    import X from "@lucide/svelte/icons/x";
    import ListStart from "@lucide/svelte/icons/list-start";
    import ListPlus from "@lucide/svelte/icons/list-plus";
    import ListMusic from "@lucide/svelte/icons/list-music";
    import Heart from "@lucide/svelte/icons/heart";
    import HeartOff from "@lucide/svelte/icons/heart-off";
    import ListMinus from "@lucide/svelte/icons/list-minus";
    import { selection } from "$lib/stores/selection.svelte";
    import { contextMenu } from "$lib/stores/contextMenu.svelte";
    import { player } from "$lib/stores/player.svelte";
    import { favorites } from "$lib/stores/favorites.svelte";
    import { playlists } from "$lib/stores/playlists.svelte";
    import { toast } from "$lib/stores/toast.svelte";
    import { countLabel } from "$lib/types";
    import PlaylistPicker from "./PlaylistPicker.svelte";

    let picking = $state(false);
    let busy = $state(false);
    let pickerEl = $state<HTMLElement | null>(null);
    let pickerButton = $state<HTMLButtonElement | null>(null);

    const count = $derived(selection.count);
    const label = $derived(countLabel(count, "song"));
    const disabled = $derived(count === 0 || busy);

    $effect(() => {
        if (!selection.active) picking = false;
    });

    function enqueue(position: "next" | "end") {
        player.enqueue(selection.songs, position);
        toast.success(position === "next" ? `Playing ${label} next` : `Added ${label} to queue`);
        selection.clear();
    }

    async function favorite(on: boolean) {
        busy = true;
        const ids = selection.songs.map((song) => song.id);
        if (await favorites.setSongs(ids, on)) {
            toast.success(on ? `Added ${label} to favorites` : `Removed ${label} from favorites`);
        } else {
            toast.error("Failed to update favorites");
        }
        busy = false;
    }

    async function removeFromPlaylist(playlistId: number) {
        busy = true;
        const removed = label;
        try {
            await playlists.removeSongs(playlistId, selection.songs.map((song) => song.id));
            toast.success(`Removed ${removed} from playlist`);
            selection.clear();
        } catch {
            toast.error("Failed to remove from playlist");
        } finally {
            busy = false;
        }
    }

    function closePicker() {
        picking = false;
        pickerButton?.focus();
    }

    function handleWindowKeydown(e: KeyboardEvent) {
        if (e.key !== "Escape" || !selection.active || contextMenu.isOpen) return;
        if (picking) closePicker();
        else selection.clear();
    }

    // The path is taken at dispatch, so a click that removes its own target
    // (such as "New playlist" swapping in the form) still counts as inside.
    function handleWindowClick(e: MouseEvent) {
        const path = e.composedPath();
        if (picking && !path.some((node) => node === pickerEl || node === pickerButton)) picking = false;
    }

    function focusFirst(node: HTMLElement) {
        node.querySelector<HTMLElement>("button")?.focus();
    }
</script>

<svelte:window onkeydown={handleWindowKeydown} onclick={handleWindowClick} />

{#snippet action(text: string, Icon: Component, onclick: () => void)}
    <button
        {onclick}
        {disabled}
        aria-label={text}
        title={text}
        class="flex items-center gap-2 p-2.5 lg:px-3 rounded-full text-sm text-zinc-300 hover:text-zinc-100 hover:bg-zinc-800 disabled:opacity-40 disabled:hover:bg-transparent"
    >
        <Icon size={18} />
        <span class="hidden lg:inline">{text}</span>
    </button>
{/snippet}

{#if selection.active}
    <div
        transition:fly={{ y: 8, duration: 180, easing: cubicOut }}
        role="toolbar"
        aria-label="Selected songs"
        class="fixed top-0 inset-x-0 z-40 md:static md:z-auto shrink-0 bg-zinc-900 border-b md:border-b-0 md:border-t border-zinc-800"
    >
        <div class="flex items-center gap-1 h-16 px-2 md:px-4">
            <button
                onclick={selection.clear}
                aria-label="Clear selection"
                title="Clear selection (Esc)"
                class="p-2.5 rounded-full text-zinc-400 hover:text-zinc-100 hover:bg-zinc-800"
            >
                <X size={20} />
            </button>
            <p class="flex-1 min-w-0 truncate text-sm font-medium" aria-live="polite">
                {count === 0 ? "Select songs" : `${count} selected`}
            </p>
            {@render action("Play next", ListStart, () => enqueue("next"))}
            {@render action("Add to queue", ListPlus, () => enqueue("end"))}
            <div class="md:relative">
                <button
                    bind:this={pickerButton}
                    onclick={() => (picking = !picking)}
                    {disabled}
                    aria-label="Add to playlist"
                    aria-haspopup="menu"
                    aria-expanded={picking}
                    title="Add to playlist"
                    class="flex items-center gap-2 p-2.5 lg:px-3 rounded-full text-sm text-zinc-300 hover:text-zinc-100 hover:bg-zinc-800 disabled:opacity-40 disabled:hover:bg-transparent {picking
                        ? 'bg-zinc-800 text-zinc-100'
                        : ''}"
                >
                    <ListMusic size={18} />
                    <span class="hidden lg:inline">Add to playlist</span>
                </button>
                {#if picking}
                    <div
                        bind:this={pickerEl}
                        {@attach focusFirst}
                        transition:fly={{ y: 6, duration: 160, easing: cubicOut }}
                        class="fixed inset-x-2 top-[4.5rem] md:absolute md:inset-x-auto md:top-auto md:right-0 md:bottom-full md:mb-2 md:w-64 py-1 max-h-80 overflow-y-auto scrollbar-thin bg-zinc-800 border border-zinc-700 rounded-lg shadow-2xl shadow-black/40"
                    >
                        <PlaylistPicker
                            songIds={selection.songs.map((song) => song.id)}
                            ondone={() => {
                                picking = false;
                                selection.clear();
                            }}
                        />
                    </div>
                {/if}
            </div>
            {@render action("Favorite", Heart, () => favorite(true))}
            {@render action("Unfavorite", HeartOff, () => favorite(false))}
            {#if selection.playlistId !== undefined}
                {@const playlistId = selection.playlistId}
                {@render action("Remove from playlist", ListMinus, () => removeFromPlaylist(playlistId))}
            {/if}
        </div>
    </div>
{/if}
