import { error } from '@sveltejs/kit';
import { SvelteMap, SvelteSet } from 'svelte/reactivity';
import { api, ApiError } from '$lib/api';
import type { Playlist, Stats, PlayHistory, Insights, HomeData, FavoritesData, AlbumDetail, ArtistDetail } from '$lib/types';

export interface StatsBundle {
    stats: Stats;
    history: PlayHistory[];
    insights: Insights;
}

/* Route loads read through these caches, so a failed request becomes the
   page error with the server's status. `noun` names what a detail route
   shows, for the missing and private cases. */
function pageError(err: unknown, noun?: string): never {
    if (!(err instanceof ApiError)) throw err;
    if (noun && err.status === 404) missing(noun);
    if (noun && err.status === 403) error(403, `This ${noun} is private.`);
    error(err.status, err.message);
}

function missing(noun: string): never {
    error(404, `This ${noun} doesn't exist or was removed.`);
}

/* Singleton cache for routes that fetch a single resource. */
function createCache<T>(fetcher: () => Promise<T>) {
    let data = $state<T | null>(null);
    let promise: Promise<T> | null = null;

    async function load(force = false): Promise<T> {
        if (data && !force) return data;
        if (promise && !force) return promise;

        promise = fetcher()
            .then((result) => {
                data = result;
                promise = null;
                return result;
            })
            .catch((err) => {
                promise = null;
                pageError(err);
            });
        return promise;
    }

    return {
        get data() { return data; },
        get hasData() { return data !== null; },
        load,
        invalidate() { data = null; promise = null; },
        set(value: T) { data = value; }
    };
}

/* Per-id cache for /:id detail routes. Uses SvelteMap/SvelteSet for
   proper reactivity without manual reassignment. */
function createKeyedCache<T>(noun: string, fetcher: (id: number) => Promise<T>) {
    const entries = new SvelteMap<number, T>();
    const loadingKeys = new SvelteSet<number>();
    const promises = new Map<number, Promise<T>>();

    async function load(id: number, force = false): Promise<T> {
        const existing = entries.get(id);
        if (existing && !force) return existing;

        const inflight = promises.get(id);
        if (inflight && !force) return inflight;

        loadingKeys.add(id);
        const p = fetcher(id)
            .then((result) => {
                entries.set(id, result);
                loadingKeys.delete(id);
                promises.delete(id);
                return result;
            })
            .catch((err) => {
                loadingKeys.delete(id);
                promises.delete(id);
                pageError(err, noun);
            });
        promises.set(id, p);
        return p;
    }

    return {
        parseId(param: string): number {
            const id = Number(param);
            if (!Number.isInteger(id) || id <= 0) missing(noun);
            return id;
        },
        get(id: number): T | undefined { return entries.get(id); },
        has(id: number): boolean { return entries.has(id); },
        isLoading(id: number): boolean { return loadingKeys.has(id); },
        load,
        set(id: number, value: T) { entries.set(id, value); },
        invalidate(id?: number) {
            if (id === undefined) {
                entries.clear();
                promises.clear();
            } else {
                entries.delete(id);
                promises.delete(id);
            }
        }
    };
}

export const homeCache = createCache<HomeData>(() => api.getHome());
export const favoritesPageCache = createCache<FavoritesData>(() => api.getFavorites());

export const albumDetailCache = createKeyedCache<AlbumDetail>('album', (id) => api.getAlbum(id));
export const artistDetailCache = createKeyedCache<ArtistDetail>('artist', (id) => api.getArtist(id));
export const playlistDetailCache = createKeyedCache<Playlist>('playlist', (id) => api.getPlaylist(id));

/* Stats has a period selector, so it's keyed by period string. */
const statsEntries = new SvelteMap<string, StatsBundle>();
const statsPromises = new Map<string, Promise<StatsBundle>>();
let insightsAndHistory: { history: PlayHistory[]; insights: Insights } | null = null;

export const statsCache = {
    get(period: string): StatsBundle | undefined { return statsEntries.get(period); },
    has(period: string): boolean { return statsEntries.has(period); },
    async load(period: string, force = false): Promise<StatsBundle> {
        const existing = statsEntries.get(period);
        if (existing && !force) return existing;

        const inflight = statsPromises.get(period);
        if (inflight && !force) return inflight;

        const p = (async () => {
            const [stats, ...rest] = await Promise.all([
                api.getStats(period),
                insightsAndHistory ? Promise.resolve(insightsAndHistory.history) : api.getHistory(50, 0),
                insightsAndHistory ? Promise.resolve(insightsAndHistory.insights) : api.getInsights(),
            ]);
            const history = rest[0];
            const insights = rest[1];
            insightsAndHistory = { history, insights };
            const bundle: StatsBundle = { stats, history, insights };
            statsEntries.set(period, bundle);
            statsPromises.delete(period);
            return bundle;
        })().catch((err) => {
            statsPromises.delete(period);
            pageError(err);
        });
        statsPromises.set(period, p);
        return p;
    },
    invalidate() {
        statsEntries.clear();
        statsPromises.clear();
        insightsAndHistory = null;
    }
};
