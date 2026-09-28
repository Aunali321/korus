import { invalidate } from '$app/navigation';
import { api } from '$lib/api';
import type { Playlist, Song } from '$lib/types';
import { createPager } from './pager.svelte';
import { playlistDetailCache } from './pageData.svelte';

const PAGE_SIZE = 50;

function pagerFor(owned: boolean) {
    return createPager<Playlist>(
        (offset, limit, signal) => api.getPlaylists(limit, offset, owned, signal),
        PAGE_SIZE,
    );
}

/* `all` backs the playlists page and `owned` every add-to-playlist list. */
function createPlaylistsStore() {
    let all = $state.raw(pagerFor(false));
    let owned = $state.raw(pagerFor(true));

    function reset() {
        all.abort();
        owned.abort();
        all = pagerFor(false);
        owned = pagerFor(true);
    }

    function created(playlist: Playlist) {
        all.prepend(playlist);
        owned.prepend(playlist);
    }

    async function changed(playlist: Playlist) {
        const swap = (p: Playlist) => (p.id === playlist.id ? playlist : p);
        all.map(swap);
        owned.map(swap);
        playlistDetailCache.set(playlist.id, playlist);
        await invalidate(`app:playlist-${playlist.id}`);
    }

    function removed(id: number) {
        all.remove((p) => p.id === id);
        owned.remove((p) => p.id === id);
        playlistDetailCache.invalidate(id);
    }

    // Song counts and the fallback cover change with the songs, so the lists
    // reload rather than guess what the server skipped.
    async function songsChanged(id: number) {
        reset();
        playlistDetailCache.invalidate(id);
        await invalidate(`app:playlist-${id}`);
    }

    function reordered(playlist: Playlist, songs: Song[]) {
        playlistDetailCache.set(playlist.id, { ...playlist, songs, first_song_id: songs[0]?.id });
        reset();
    }

    async function addSongs(id: number, songIds: number[]) {
        await api.addToPlaylist(id, songIds);
        await songsChanged(id);
    }

    async function removeSongs(id: number, songIds: number[]) {
        await api.removeFromPlaylist(id, songIds);
        await songsChanged(id);
    }

    return {
        get all() { return all; },
        get owned() { return owned; },
        created,
        changed,
        removed,
        reordered,
        songsChanged,
        addSongs,
        removeSongs,
        reset,
    };
}

export const playlists = createPlaylistsStore();
