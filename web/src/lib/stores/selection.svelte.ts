import { onDestroy, untrack } from 'svelte';
import { SvelteSet } from 'svelte/reactivity';
import { beforeNavigate } from '$app/navigation';
import type { Song } from '$lib/types';

/* Multi-select over the track list on screen. The list registers itself
   through `selectable`, so ranges follow its order and actions know whether
   it is the user's own playlist. */
function createSelectionStore() {
    let owner: object | null = null;
    let scope = $state.raw<Song[]>([]);
    let playlistId = $state<number | undefined>();
    let active = $state(false);
    const ids = new SvelteSet<number>();
    let anchor: number | null = null;

    const songs = $derived(scope.filter((song) => ids.has(song.id)));

    function attach(by: object, list: Song[], playlist?: number) {
        owner = by;
        scope = list;
        playlistId = playlist;
        const present = new Set(list.map((song) => song.id));
        untrack(() => {
            for (const id of [...ids]) {
                if (!present.has(id)) ids.delete(id);
            }
        });
    }

    function detach(by: object) {
        if (owner !== by) return;
        owner = null;
        clear();
        scope = [];
        playlistId = undefined;
    }

    function toggle(id: number) {
        active = true;
        if (ids.has(id)) ids.delete(id);
        else ids.add(id);
        anchor = id;
    }

    // extend selects every row between the last toggled one and `id`.
    function extend(id: number) {
        const from = anchor === null ? -1 : scope.findIndex((song) => song.id === anchor);
        const to = scope.findIndex((song) => song.id === id);
        if (from < 0 || to < 0) {
            toggle(id);
            return;
        }
        active = true;
        for (let i = Math.min(from, to); i <= Math.max(from, to); i++) ids.add(scope[i].id);
    }

    function start() {
        active = true;
    }

    function clear() {
        active = false;
        ids.clear();
        anchor = null;
    }

    return {
        get active() { return active; },
        get count() { return ids.size; },
        get songs() { return songs; },
        get playlistId() { return playlistId; },
        has: (id: number) => ids.has(id),
        inScope: (id: number) => scope.some((song) => song.id === id),
        attach,
        detach,
        toggle,
        extend,
        start,
        clear,
    };
}

export const selection = createSelectionStore();

// selectable makes the calling component's track list the selection scope.
// Leaving the page or changing its query ends the selection.
export function selectable(list: () => Song[], playlistId?: () => number | undefined) {
    const owner = {};
    $effect(() => selection.attach(owner, list(), playlistId?.()));
    beforeNavigate(selection.clear);
    onDestroy(() => selection.detach(owner));
}
