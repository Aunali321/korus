<script lang="ts">
    import MicVocal from "@lucide/svelte/icons/mic-vocal";
    import Disc3 from "@lucide/svelte/icons/disc-3";
    import Play from "@lucide/svelte/icons/play";
    import { api } from "$lib/api";
    import { player } from "$lib/stores/player.svelte";
    import Card from "$lib/components/Card.svelte";
    import TrackRow from "$lib/components/TrackRow.svelte";
    import ShuffleButton from "$lib/components/ShuffleButton.svelte";
    import SelectButton from "$lib/components/SelectButton.svelte";
    import { selectable } from "$lib/stores/selection.svelte";
    import { getAlbumArtistName } from "$lib/types";
    import type { PageData } from "./$types";

    let { data }: { data: PageData } = $props();

    let activeTab = $state<"songs" | "albums" | "artists">("songs");

    const songs = $derived(data.favorites.songs);
    const albums = $derived(data.favorites.albums);
    const artists = $derived(data.favorites.artists);

    selectable(() => (activeTab === "songs" ? songs : []));
</script>

<div class="p-6 space-y-6">
    <h2 class="text-3xl font-bold">Favorites</h2>

    <div class="flex gap-2 border-b border-zinc-800 pb-2">
        {#each [["songs", `Songs (${songs.length})`], ["albums", `Albums (${albums.length})`], ["artists", `Artists (${artists.length})`]] as [tab, label]}
            <button
                onclick={() => (activeTab = tab as typeof activeTab)}
                class="px-4 py-2 rounded-full text-sm {activeTab === tab
                    ? 'bg-emerald-500 text-black'
                    : 'text-zinc-400 hover:text-zinc-100 hover:bg-zinc-800'}"
            >
                {label}
            </button>
        {/each}
    </div>

    {#if activeTab === "songs"}
        {#if songs.length > 0}
            <div class="flex items-center gap-2">
                <button
                    onclick={() => player.playQueue(songs, 0)}
                    class="px-5 py-2.5 bg-emerald-500 hover:bg-emerald-600 text-black font-semibold rounded-full flex items-center gap-2"
                >
                    <Play size={18} fill="currentColor" />
                    Play All
                </button>
                <ShuffleButton {songs} />
                <SelectButton />
            </div>
            <div class="space-y-1">
                {#each songs as song, i (song.id)}
                    <TrackRow {song} index={i} {songs} />
                {/each}
            </div>
        {:else}
            <div class="text-center py-12 text-zinc-500">
                <p>No favorite songs yet</p>
            </div>
        {/if}
    {:else if activeTab === "albums"}
        {#if albums.length > 0}
            <div class="grid grid-cols-2 md:grid-cols-3 lg:grid-cols-5 gap-4">
                {#each albums as album (album.id)}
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
        {:else}
            <div class="text-center py-12 text-zinc-500">
                <p>No favorite albums yet</p>
            </div>
        {/if}
    {:else if activeTab === "artists"}
        {#if artists.length > 0}
            <div class="grid grid-cols-2 md:grid-cols-4 lg:grid-cols-6 gap-4">
                {#each artists as artist (artist.id)}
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
        {:else}
            <div class="text-center py-12 text-zinc-500">
                <p>No followed artists yet</p>
            </div>
        {/if}
    {/if}
</div>
