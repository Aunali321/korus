import { invalidate } from '$app/navigation';
import { api } from '$lib/api';
import { favoritesPageCache } from './pageData.svelte';

export type FavoriteKind = 'song' | 'album' | 'artist';

function createFavoritesStore() {
    let songIds = $state<Set<number>>(new Set());
    let albumIds = $state<Set<number>>(new Set());
    let artistIds = $state<Set<number>>(new Set());
    let loaded = $state(false);
    let promise: Promise<void> | null = null;

    async function load() {
        if (loaded) return;
        if (promise) return promise;

        promise = api.getFavorites().then((data) => {
            songIds = new Set((data.songs || []).map(s => s.id));
            albumIds = new Set((data.albums || []).map(a => a.id));
            artistIds = new Set((data.artists || []).map(a => a.id));
            loaded = true;
            promise = null;
        }).catch((err) => {
            console.error('Failed to load favorites:', err);
            promise = null;
        });

        return promise;
    }

    function idsFor(kind: FavoriteKind): Set<number> {
        if (kind === 'song') return songIds;
        if (kind === 'album') return albumIds;
        return artistIds;
    }

    // applyLocal reflects a change that already happened on the server.
    function applyLocal(kind: FavoriteKind, ids: number[], on: boolean) {
        const next = new Set(idsFor(kind));
        for (const id of ids) {
            if (on) next.add(id);
            else next.delete(id);
        }

        if (kind === 'song') songIds = next;
        else if (kind === 'album') albumIds = next;
        else artistIds = next;

        favoritesPageCache.invalidate();
        invalidate('app:favorites');
    }

    async function commit(kind: FavoriteKind, ids: number[], on: boolean, send: () => Promise<unknown>): Promise<boolean> {
        try {
            await send();
            applyLocal(kind, ids, on);
            return true;
        } catch (err) {
            console.error(`Failed to update ${kind} favorites:`, err);
            return false;
        }
    }

    function setSongs(ids: number[], on: boolean): Promise<boolean> {
        return commit('song', ids, on, () => (on ? api.favoriteSongs(ids) : api.unfavoriteSongs(ids)));
    }

    function setAlbum(id: number, on: boolean): Promise<boolean> {
        return commit('album', [id], on, () => (on ? api.favoriteAlbum(id) : api.unfavoriteAlbum(id)));
    }

    function setArtist(id: number, on: boolean): Promise<boolean> {
        return commit('artist', [id], on, () => (on ? api.followArtist(id) : api.unfollowArtist(id)));
    }

    function isFavorite(songId: number): boolean {
        return songIds.has(songId);
    }

    function isAlbumFavorite(albumId: number): boolean {
        return albumIds.has(albumId);
    }

    function isArtistFollowed(artistId: number): boolean {
        return artistIds.has(artistId);
    }

    function reset() {
        songIds = new Set();
        albumIds = new Set();
        artistIds = new Set();
        loaded = false;
        promise = null;
    }

    return {
        get loaded() { return loaded; },
        load,
        isFavorite,
        isAlbumFavorite,
        isArtistFollowed,
        toggle: (songId: number) => setSongs([songId], !songIds.has(songId)),
        toggleAlbum: (albumId: number) => setAlbum(albumId, !albumIds.has(albumId)),
        toggleArtist: (artistId: number) => setArtist(artistId, !artistIds.has(artistId)),
        setSongs,
        // applyRemote records a change made elsewhere, such as by the assistant.
        applyRemote: (kind: FavoriteKind, id: number, on: boolean) => applyLocal(kind, [id], on),
        reset
    };
}

export const favorites = createFavoritesStore();
