import type { User } from '$lib/types';
import { api, setTokens, clearTokens, onSessionExpired } from '$lib/api';
import { favorites } from './favorites.svelte';
import { browse } from './browse.svelte';
import { playlists } from './playlists.svelte';
import { settings } from './settings.svelte';
import { player } from './player.svelte';
import { ask } from './ask.svelte';
import { search } from './search.svelte';
import {
    homeCache,
    favoritesPageCache,
    albumDetailCache,
    artistDetailCache,
    playlistDetailCache,
    statsCache,
} from './pageData.svelte';

let initPromise: Promise<void> | null = null;

function createAuthStore() {
    let user = $state<User | null>(null);
    let isAuthenticated = $state(false);
    let isLoading = $state(true);

    async function init() {
        if (initPromise) return initPromise;

        initPromise = (async () => {
            if (typeof localStorage === 'undefined') {
                isLoading = false;
                return;
            }

            const token = localStorage.getItem('korus_access_token');
            if (!token) {
                isLoading = false;
                return;
            }

            try {
                user = await api.me();
                isAuthenticated = true;
                await settings.load();
            } catch {
                clearTokens();
            } finally {
                isLoading = false;
            }
        })();

        return initPromise;
    }

    async function waitForInit() {
        if (initPromise) await initPromise;
    }

    async function login(username: string, password: string) {
        const res = await api.login(username, password);
        setTokens(res.access_token, res.refresh_token);
        user = res.user;
        isAuthenticated = true;
        await settings.load();
        await player.loadState();
    }

    async function register(username: string, email: string, password: string) {
        const res = await api.register(username, email, password);
        setTokens(res.access_token, res.refresh_token);
        user = res.user;
        isAuthenticated = true;
        await settings.load();
        await player.loadState();
    }

    function logout() {
        api.logout().catch(() => { });
        endSession();
    }

    function endSession() {
        clearTokens();
        user = null;
        isAuthenticated = false;
        initPromise = null;
        favorites.reset();
        browse.reset();
        settings.reset();
        player.reset();
        homeCache.invalidate();
        favoritesPageCache.invalidate();
        playlists.reset();
        albumDetailCache.invalidate();
        artistDetailCache.invalidate();
        playlistDetailCache.invalidate();
        statsCache.invalidate();
        ask.reset();
        search.reset();
    }

    onSessionExpired(endSession);

    return {
        get user() { return user; },
        get isAuthenticated() { return isAuthenticated; },
        get isLoading() { return isLoading; },
        get isAdmin() { return user?.role === 'admin'; },
        owns(ownerId: number) { return user?.id === ownerId; },
        init,
        waitForInit,
        login,
        register,
        logout
    };
}

export const auth = createAuthStore();
