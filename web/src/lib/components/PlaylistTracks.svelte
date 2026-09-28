<script lang="ts">
    import { tick } from "svelte";
    import { flip } from "svelte/animate";
    import GripVertical from "@lucide/svelte/icons/grip-vertical";
    import { api } from "$lib/api";
    import { playlists } from "$lib/stores/playlists.svelte";
    import { selectable } from "$lib/stores/selection.svelte";
    import { toast } from "$lib/stores/toast.svelte";
    import type { Playlist, Song } from "$lib/types";
    import TrackRow from "./TrackRow.svelte";

    const EDGE_ZONE = 80;
    const SCROLL_STEP = 12;

    let { playlist, songs, owned }: { playlist: Playlist; songs: Song[]; owned: boolean } = $props();

    const id = $props.id();

    // order is what the list shows; confirmed is the last order the server
    // accepted, restored when a save fails.
    let order = $derived(songs);
    let confirmed = $derived(songs);
    let dragging = $state<number | null>(null);
    let announcement = $state("");
    let listEl: HTMLElement;
    let dragStart: Song[] = [];
    let pointerY = 0;
    let frame = 0;
    let saving = false;
    let pending: Song[] | null = null;

    selectable(() => order, () => (owned ? playlist.id : undefined));

    function move(from: number, to: number) {
        const next = order.toSpliced(from, 1);
        next.splice(to, 0, order[from]);
        order = next;
    }

    // Saves run one at a time and only the newest order waiting is sent, so
    // quick successive moves never land out of order.
    async function save(next: Song[]) {
        pending = next;
        if (saving) return;
        saving = true;
        const before = confirmed;
        while (pending) {
            const attempt = pending;
            pending = null;
            try {
                await api.reorderPlaylist(playlist.id, attempt.map((song) => song.id));
                confirmed = attempt;
            } catch {
                if (pending) continue;
                order = confirmed;
                toast.error("Failed to reorder playlist");
            }
        }
        saving = false;
        if (confirmed !== before) playlists.reordered(playlist, confirmed);
    }

    function startDrag(e: PointerEvent, song: Song) {
        if (e.button !== 0) return;
        e.preventDefault();
        dragging = song.id;
        dragStart = order;
        pointerY = e.clientY;
        frame = requestAnimationFrame(step);
    }

    function dragMove(e: PointerEvent) {
        if (dragging !== null) pointerY = e.clientY;
    }

    function endDrag() {
        if (dragging === null) return;
        cancelAnimationFrame(frame);
        dragging = null;
        if (order !== dragStart) save(order);
    }

    // step runs every frame of a drag: it scrolls near the edges and moves the
    // dragged row to the slot under the pointer. Layout offsets are used
    // because rows animating into place have transformed bounding boxes.
    function step() {
        autoScroll();
        const y = pointerY - listEl.getBoundingClientRect().top;
        const rows = [...listEl.children] as HTMLElement[];
        const hit = rows.findIndex((row) => y < row.offsetTop + row.offsetHeight);
        const to = hit < 0 ? rows.length - 1 : hit;
        const from = order.findIndex((song) => song.id === dragging);
        if (to !== from) move(from, to);
        frame = requestAnimationFrame(step);
    }

    function autoScroll() {
        const scroller = listEl.closest("main");
        if (!scroller) return;
        const rect = scroller.getBoundingClientRect();
        const bottom = rect.bottom - parseFloat(getComputedStyle(scroller).paddingBottom);
        if (pointerY < rect.top + EDGE_ZONE) scroller.scrollBy(0, -SCROLL_STEP);
        else if (pointerY > bottom - EDGE_ZONE) scroller.scrollBy(0, SCROLL_STEP);
    }

    async function moveByKey(e: KeyboardEvent, song: Song) {
        const step = e.key === "ArrowUp" ? -1 : e.key === "ArrowDown" ? 1 : 0;
        if (!step) return;
        e.preventDefault();
        const from = order.findIndex((s) => s.id === song.id);
        const to = from + step;
        if (to < 0 || to >= order.length) return;
        move(from, to);
        announcement = `${song.title} moved to position ${to + 1} of ${order.length}`;
        save(order);
        // Moving the row in the DOM can drop focus from its handle.
        await tick();
        listEl.querySelector<HTMLElement>(`[data-handle="${song.id}"]`)?.focus();
    }
</script>

<!-- The drag is followed on the window: moving a row in the DOM drops any
     pointer capture held by its handle. -->
<svelte:window onpointermove={dragMove} onpointerup={endDrag} onpointercancel={endDrag} />

<p class="sr-only" aria-live="polite">{announcement}</p>
{#if owned}
    <p id="{id}-help" class="sr-only">Drag, or press the up and down arrow keys, to move the track.</p>
{/if}

<div bind:this={listEl} class="relative space-y-1">
    {#each order as song, i (song.id)}
        <div
            animate:flip={{ duration: 180 }}
            class="row flex items-center gap-1 rounded-lg"
            class:dragging={dragging === song.id}
        >
            {#if owned}
                <button
                    data-handle={song.id}
                    onpointerdown={(e) => startDrag(e, song)}
                    onkeydown={(e) => moveByKey(e, song)}
                    aria-label="Move {song.title}"
                    aria-describedby="{id}-help"
                    class="handle p-1.5 rounded text-zinc-500 hover:text-zinc-100 cursor-grab touch-none"
                >
                    <GripVertical size={16} />
                </button>
            {/if}
            <div class="flex-1 min-w-0">
                <TrackRow {song} index={i} songs={order} playlistId={owned ? playlist.id : undefined} />
            </div>
        </div>
    {/each}
</div>

<style>
    .row.dragging {
        position: relative;
        z-index: 10;
        background-color: rgb(39 39 42);
        box-shadow: 0 12px 28px -12px rgba(0, 0, 0, 0.7);
    }
    .row.dragging .handle {
        cursor: grabbing;
        color: rgb(52 211 153);
    }
</style>
