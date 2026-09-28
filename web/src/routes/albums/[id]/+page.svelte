<script lang="ts">
    import Heart from "@lucide/svelte/icons/heart";
    import Clock from "@lucide/svelte/icons/clock";
    import Disc3 from "@lucide/svelte/icons/disc-3";
    import { page } from "$app/state";
    import { api } from "$lib/api";
    import { player } from "$lib/stores/player.svelte";
    import { favorites } from "$lib/stores/favorites.svelte";
    import TrackRow from "$lib/components/TrackRow.svelte";
    import DetailHeader from "$lib/components/DetailHeader.svelte";
    import PlayButton from "$lib/components/PlayButton.svelte";
    import ShuffleButton from "$lib/components/ShuffleButton.svelte";
    import SelectButton from "$lib/components/SelectButton.svelte";
    import ShareButton from "$lib/components/ShareButton.svelte";
    import { selectable } from "$lib/stores/selection.svelte";
    import { getAlbumArtistName, countLabel } from "$lib/types";
    import type { PageData } from "./$types";

    let { data }: { data: PageData } = $props();

    const album = $derived(data.album);
    const songs = $derived(album.songs ?? []);
    const sharedSongId = $derived(Number(page.url.searchParams.get("song")));

    selectable(() => songs);
    const totalMinutes = $derived(
        Math.floor(songs.reduce((acc, s) => acc + (s.duration || 0), 0) / 60),
    );
</script>

<div class="p-4 md:p-6">
    <DetailHeader
        label="Album"
        title={album.title}
        src={api.getArtworkUrl(album.id, "album")}
        icon={Disc3}
    >
        {#snippet meta()}
            {#if album.artist?.id}
                <a href="/artists/{album.artist.id}" class="text-zinc-100 hover:underline">
                    {album.artist.name}
                </a>
            {:else}
                <span>{getAlbumArtistName(album)}</span>
            {/if}
            {#if album.year}
                <span aria-hidden="true">•</span>
                <span>{album.year}</span>
            {/if}
            <span aria-hidden="true">•</span>
            <span>{countLabel(songs.length, "song")}</span>
            <span aria-hidden="true">•</span>
            <span>{totalMinutes} min</span>
        {/snippet}
        {#snippet actions()}
            <PlayButton label="Play album" disabled={songs.length === 0} onclick={() => player.playQueue(songs, 0)} />
            <ShuffleButton {songs} />
            <SelectButton disabled={songs.length === 0} />
            <button
                onclick={() => favorites.toggleAlbum(album.id)}
                aria-label="Favorite album"
                aria-pressed={favorites.isAlbumFavorite(album.id)}
                class="p-3 hover:bg-zinc-800 rounded-full"
            >
                <Heart
                    size={22}
                    class={favorites.isAlbumFavorite(album.id)
                        ? "text-red-500 fill-red-500"
                        : "text-zinc-400 hover:text-red-400"}
                />
            </button>
            <ShareButton label="Share album" title={album.title} path="/albums/{album.id}" />
        {/snippet}
    </DetailHeader>

    <div class="border-b border-zinc-800 pb-2 mb-2 flex items-center text-xs text-zinc-500 uppercase tracking-wider px-3">
        <span class="w-10">#</span>
        <span class="flex-1">Title</span>
        <Clock size={14} class="mr-3" />
    </div>

    <div class="space-y-1">
        {#each songs as song, i (song.id)}
            <TrackRow {song} index={i} {songs} showAlbum={false} spotlight={song.id === sharedSongId} />
        {/each}
    </div>
</div>
