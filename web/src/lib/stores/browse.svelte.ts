import { api } from '$lib/api';
import type { AlbumSort, ArtistSort, BrowseQuery, Page, SongSort, SortOrder } from '$lib/types';
import { createPager, type Pager } from './pager.svelte';

const PAGE_SIZE = 100;

type Fetch<T, S extends string> = (
    query: BrowseQuery<S>,
    limit: number,
    offset: number,
    signal: AbortSignal,
) => Promise<Page<T>>;

// The server sorts newest first by default and every other key A to Z.
function defaultOrder(sort: string): SortOrder {
    return sort === 'added' ? 'desc' : 'asc';
}

/* Keeps the pager for the query on screen, so returning to it is instant,
   and aborts the previous one when the query changes so a stale response
   never lands in the new list. */
function createBrowser<T, S extends string>(sorts: Record<S, string>, fetch: Fetch<T, S>) {
    let key: string | null = null;
    let pager: Pager<T> | null = null;

    function parse(params: URLSearchParams): BrowseQuery<S> {
        const sortParam = params.get('sort');
        const sort = (sortParam && Object.hasOwn(sorts, sortParam) ? sortParam : 'added') as S;
        const orderParam = params.get('order');
        const order = orderParam === 'asc' || orderParam === 'desc' ? orderParam : defaultOrder(sort);
        return { sort, order, q: params.get('q')?.trim() ?? '' };
    }

    function search(query: BrowseQuery<S>): string {
        const params = new URLSearchParams();
        if (query.sort !== 'added') params.set('sort', query.sort);
        if (query.order !== defaultOrder(query.sort)) params.set('order', query.order);
        if (query.q) params.set('q', query.q);
        const s = params.toString();
        return s ? `?${s}` : '';
    }

    function open(query: BrowseQuery<S>): Pager<T> {
        const next = search(query);
        if (pager && key === next && !pager.failed) return pager;
        pager?.abort();
        key = next;
        pager = createPager<T>((offset, limit, signal) => fetch(query, limit, offset, signal), PAGE_SIZE);
        return pager;
    }

    function reset() {
        pager?.abort();
        pager = null;
        key = null;
    }

    return { sorts, defaultOrder, parse, search, open, reset };
}

export type Browser<S extends string> = Pick<ReturnType<typeof createBrowser<unknown, S>>, 'sorts' | 'defaultOrder' | 'search'>;

const songSorts: Record<Exclude<SongSort, 'random'>, string> = {
    added: 'Recently added',
    title: 'Title',
    artist: 'Artist',
    album: 'Album',
    year: 'Year',
};

const albumSorts: Record<AlbumSort, string> = {
    added: 'Recently added',
    title: 'Title',
    artist: 'Artist',
    year: 'Year',
};

const artistSorts: Record<ArtistSort, string> = {
    added: 'Recently added',
    name: 'Name',
};

export const browse = {
    songs: createBrowser(songSorts, api.browseSongs),
    albums: createBrowser(albumSorts, api.browseAlbums),
    artists: createBrowser(artistSorts, api.browseArtists),
    reset() {
        browse.songs.reset();
        browse.albums.reset();
        browse.artists.reset();
    },
};
