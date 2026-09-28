<script lang="ts">
    import ListMusic from "@lucide/svelte/icons/list-music";
    import MicVocal from "@lucide/svelte/icons/mic-vocal";
    import Disc3 from "@lucide/svelte/icons/disc-3";
    import SearchIcon from "@lucide/svelte/icons/search";
    import { api } from "$lib/api";
    import { player } from "$lib/stores/player.svelte";
    import { settings } from "$lib/stores/settings.svelte";
    import { search, type SearchTab } from "$lib/stores/search.svelte";
    import type { Song } from "$lib/types";
    import { getAlbumArtistName, countLabel } from "$lib/types";
    import Card from "$lib/components/Card.svelte";
    import TrackRow from "$lib/components/TrackRow.svelte";
    import SelectButton from "$lib/components/SelectButton.svelte";
    import { selectable } from "$lib/stores/selection.svelte";

    const tabs: SearchTab[] = ["all", "songs", "albums", "artists", "playlists"];

    let loading = $state(false);
    let failed = $state(false);
    let debounceTimer: ReturnType<typeof setTimeout>;

    const songs = $derived(
        search.results?.songs.slice(0, search.activeTab === "all" ? 5 : undefined) ?? [],
    );

    selectable(() => (search.activeTab === "all" || search.activeTab === "songs" ? songs : []));

    function handleInput(e: Event) {
        const target = e.target as HTMLInputElement;
        search.setQuery(target.value);
        clearTimeout(debounceTimer);
        failed = false;
        if (!search.query.trim()) {
            search.setResults(null);
            return;
        }
        debounceTimer = setTimeout(doSearch, 300);
    }

    async function doSearch() {
        if (!search.query.trim()) return;
        loading = true;
        failed = false;
        try {
            const results = await api.search(search.query);
            search.setResults(results);
        } catch {
            failed = true;
        } finally {
            loading = false;
        }
    }

    function playSong(songs: Song[], index: number) {
        if (settings.radioEnabled) {
            player.startRadio(songs[index]);
        } else {
            player.playQueue(songs, index);
        }
    }
</script>

{#snippet empty(kind: string)}
    <div class="text-center py-12 text-zinc-500">
        <p>No {kind} found for "{search.query}"</p>
    </div>
{/snippet}

<div class="p-6 space-y-6">
    <div>
        <h2 class="text-3xl font-bold mb-4">Search</h2>
        <div class="relative max-w-xl">
            <SearchIcon
                size={20}
                class="absolute left-4 top-1/2 -translate-y-1/2 text-zinc-400"
            />
            <input
                type="text"
                value={search.query}
                oninput={handleInput}
                aria-label="Search"
                placeholder="Search songs, albums, artists..."
                class="w-full pl-12 pr-4 py-3 bg-zinc-900 border border-zinc-800 rounded-full focus:outline-none focus:ring-2 focus:ring-emerald-500 focus:border-transparent"
            />
        </div>
    </div>

    {#if loading}
        <div class="flex justify-center py-12">
            <div class="text-zinc-500">Searching...</div>
        </div>
    {:else if failed}
        <div class="text-center py-12 text-zinc-500">
            <p>Search failed</p>
            <button
                onclick={doSearch}
                class="mt-3 px-4 py-1.5 rounded-full text-sm text-zinc-100 bg-zinc-800 hover:bg-zinc-700"
            >
                Try again
            </button>
        </div>
    {:else if search.results}
        <div class="flex flex-wrap gap-2 border-b border-zinc-800 pb-2">
            {#each tabs as tab}
                <button
                    onclick={() => search.setActiveTab(tab)}
                    aria-pressed={search.activeTab === tab}
                    class="px-3 py-1.5 md:px-4 md:py-2 rounded-full text-sm transition-colors {search.activeTab ===
                    tab
                        ? 'bg-emerald-500 text-black'
                        : 'text-zinc-400 hover:text-zinc-100 hover:bg-zinc-800'}"
                >
                    {tab.charAt(0).toUpperCase() + tab.slice(1)}
                </button>
            {/each}
        </div>

        {#if search.activeTab === "all" || search.activeTab === "songs"}
            {#if search.results.songs.length > 0}
                <section>
                    <div class="flex items-center justify-between mb-2">
                        <h3 class="text-xl font-bold">Songs</h3>
                        <SelectButton />
                    </div>
                    <div class="space-y-1">
                        {#each songs as song, i (song.id)}
                            <TrackRow {song} onPlay={() => playSong(search.results!.songs, i)} />
                        {/each}
                    </div>
                </section>
            {:else if search.activeTab === "songs"}
                {@render empty("songs")}
            {/if}
        {/if}

        {#if search.activeTab === "all" || search.activeTab === "albums"}
            {#if search.results.albums.length > 0}
                <section>
                    <h3 class="text-xl font-bold mb-4">Albums</h3>
                    <div
                        class="grid grid-cols-2 md:grid-cols-4 lg:grid-cols-6 gap-4"
                    >
                        {#each search.results.albums.slice(0, search.activeTab === "all" ? 6 : undefined) as album (album.id)}
                            <Card
                                title={album.title}
                                subtitle={getAlbumArtistName(album)}
                                image={album.cover_path
                                    ? api.getArtworkUrl(album.id, "album")
                                    : undefined}
                                icon={Disc3}
                                href="/albums/{album.id}"
                            />
                        {/each}
                    </div>
                </section>
            {:else if search.activeTab === "albums"}
                {@render empty("albums")}
            {/if}
        {/if}

        {#if search.activeTab === "all" || search.activeTab === "artists"}
            {#if search.results.artists.length > 0}
                <section>
                    <h3 class="text-xl font-bold mb-4">Artists</h3>
                    <div
                        class="grid grid-cols-2 md:grid-cols-4 lg:grid-cols-6 gap-4"
                    >
                        {#each search.results.artists.slice(0, search.activeTab === "all" ? 6 : undefined) as artist (artist.id)}
                            <Card
                                title={artist.name}
                                subtitle="Artist"
                                image={artist.image_path ? api.getArtistImageUrl(artist.id) : undefined}
                                icon={MicVocal}
                                href="/artists/{artist.id}"
                                rounded
                            />
                        {/each}
                    </div>
                </section>
            {:else if search.activeTab === "artists"}
                {@render empty("artists")}
            {/if}
        {/if}

        {#if search.activeTab === "all" || search.activeTab === "playlists"}
            {#if search.results.playlists.length > 0}
                <section>
                    <h3 class="text-xl font-bold mb-4">Playlists</h3>
                    <div
                        class="grid grid-cols-2 md:grid-cols-4 lg:grid-cols-6 gap-4"
                    >
                        {#each search.results.playlists as playlist (playlist.id)}
                            <Card
                                title={playlist.name}
                                subtitle={countLabel(playlist.song_count, 'song')}
                                image={api.getPlaylistArtworkUrl(playlist)}
                                icon={ListMusic}
                                href="/playlists/{playlist.id}"
                            />
                        {/each}
                    </div>
                </section>
            {:else if search.activeTab === "playlists"}
                {@render empty("playlists")}
            {/if}
        {/if}

        {#if search.activeTab === "all" && search.results.songs.length === 0 && search.results.albums.length === 0 && search.results.artists.length === 0 && search.results.playlists.length === 0}
            {@render empty("results")}
        {/if}
    {:else if search.query}
        <div class="text-center py-12 text-zinc-500">
            <p>Type to search...</p>
        </div>
    {:else}
        <div class="text-center py-12 text-zinc-500">
            <p>Search for songs, albums, artists, or playlists</p>
        </div>
    {/if}
</div>
