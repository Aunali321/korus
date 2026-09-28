<script lang="ts">
    import Disc3 from "@lucide/svelte/icons/disc-3";
    import Radio from "@lucide/svelte/icons/radio";
    import ChevronLeft from "@lucide/svelte/icons/chevron-left";
    import ChevronRight from "@lucide/svelte/icons/chevron-right";
    import { api } from "$lib/api";
    import { player } from "$lib/stores/player.svelte";
    import { settings } from "$lib/stores/settings.svelte";
    import type { Song } from "$lib/types";
    import { getAlbumSubtitle } from "$lib/types";
    import Card from "$lib/components/Card.svelte";
    import Artwork from "$lib/components/Artwork.svelte";
    import Shelf from "$lib/components/Shelf.svelte";
    import type { PageData } from "./$types";

    let { data }: { data: PageData } = $props();

    let currentSlide = $state(0);

    const recentPlays = $derived(data.home?.recent_plays ?? []);
    const onRepeat = $derived(data.home?.on_repeat ?? []);
    const newAdditions = $derived(data.home?.new_additions ?? []);

    function playTrack(song: Song, songs: Song[]) {
        player.playQueue(
            songs,
            songs.findIndex((s) => s.id === song.id),
        );
    }

    function startRadio(song: Song) {
        player.startRadio(song);
    }

    function prevSlide() {
        currentSlide = (currentSlide - 1 + 3) % 3;
    }

    function nextSlide() {
        currentSlide = (currentSlide + 1) % 3;
    }
</script>

<div class="p-6 space-y-8">
    {#if settings.radioEnabled && recentPlays.length > 0}
        <section>
            <div class="flex items-center justify-between mb-4">
                <h3 class="text-2xl font-bold">Quick Picks</h3>
                <div class="flex gap-2">
                    <button
                        onclick={() => prevSlide()}
                        aria-label="Previous quick picks"
                        class="w-8 h-8 rounded-full bg-zinc-800 hover:bg-zinc-700 flex items-center justify-center"
                    >
                        <ChevronLeft size={16} />
                    </button>
                    <button
                        onclick={() => nextSlide()}
                        aria-label="Next quick picks"
                        class="w-8 h-8 rounded-full bg-zinc-800 hover:bg-zinc-700 flex items-center justify-center"
                    >
                        <ChevronRight size={16} />
                    </button>
                </div>
            </div>
            {#if recentPlays.slice(currentSlide * 9, (currentSlide + 1) * 9).length === 0}
                <div class="text-center py-12 text-zinc-500">
                    <p class="text-sm">No recent plays</p>
                </div>
            {:else}
                <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-3">
                    {#each recentPlays.slice(currentSlide * 9, (currentSlide + 1) * 9) as song (song.id)}
                        <button
                            onclick={() => startRadio(song)}
                            class="flex items-center gap-3 p-3 rounded-lg bg-zinc-900/50 hover:bg-zinc-800 group text-left"
                        >
                            <Artwork src={api.getArtworkUrl(song.id)} class="w-12 h-12 rounded" />
                            <div class="min-w-0 flex-1">
                                <p class="font-medium truncate text-sm">
                                    {song.title}
                                </p>
                                <p class="text-xs text-zinc-400 truncate">
                                    {song.artists?.map(a => a.name).join(', ') || "Unknown"}
                                </p>
                            </div>
                            <div class="opacity-0 group-hover:opacity-100 transition-opacity">
                                <Radio size={16} class="text-emerald-400" />
                            </div>
                        </button>
                    {/each}
                </div>
            {/if}
        </section>
    {/if}

    {#snippet songCard(song: Song, songs: Song[])}
        <Card
            title={song.title}
            subtitle={song.artists?.map(a => a.name).join(', ') || "Unknown"}
            image={api.getArtworkUrl(song.id)}
            onPlay={() => playTrack(song, songs)}
        />
    {/snippet}

    {#if recentPlays.length > 0}
        <Shelf title="Recently Played">
            {#each recentPlays.slice(0, 6) as song (song.id)}
                {@render songCard(song, recentPlays)}
            {/each}
        </Shelf>
    {/if}

    {#if onRepeat.length > 0}
        <Shelf title="On Repeat">
            {#each onRepeat as song (song.id)}
                {@render songCard(song, onRepeat)}
            {/each}
        </Shelf>
    {/if}

    {#if newAdditions.length > 0}
        <Shelf title="New Additions">
            {#each newAdditions.slice(0, 6) as album (album.id)}
                <Card
                    title={album.title}
                    subtitle={getAlbumSubtitle(album)}
                    image={album.cover_path
                        ? api.getArtworkUrl(album.id, "album")
                        : undefined}
                    icon={Disc3}
                    href="/albums/{album.id}"
                />
            {/each}
        </Shelf>
    {/if}

    {#if recentPlays.length === 0 && onRepeat.length === 0 && newAdditions.length === 0}
        <div class="text-center py-12 text-zinc-500">
            <p class="text-lg mb-2">No music yet</p>
            <p class="text-sm">
                Start by scanning your library in the Admin panel
            </p>
        </div>
    {/if}
</div>
