<script lang="ts">
    import Disc3 from "@lucide/svelte/icons/disc-3";
    import MicVocal from "@lucide/svelte/icons/mic-vocal";
    import UserPlus from "@lucide/svelte/icons/user-plus";
    import UserCheck from "@lucide/svelte/icons/user-check";
    import Radio from "@lucide/svelte/icons/radio";
    import LoaderCircle from "@lucide/svelte/icons/loader-circle";
    import { api } from "$lib/api";
    import { player } from "$lib/stores/player.svelte";
    import { favorites } from "$lib/stores/favorites.svelte";
    import { settings } from "$lib/stores/settings.svelte";
    import { toast } from "$lib/stores/toast.svelte";
    import { selectable } from "$lib/stores/selection.svelte";
    import SelectButton from "$lib/components/SelectButton.svelte";
    import Card from "$lib/components/Card.svelte";
    import DetailHeader from "$lib/components/DetailHeader.svelte";
    import PlayButton from "$lib/components/PlayButton.svelte";
    import ShareButton from "$lib/components/ShareButton.svelte";
    import TrackRow from "$lib/components/TrackRow.svelte";
    import ShuffleButton from "$lib/components/ShuffleButton.svelte";
    import ExpandableSection from "$lib/components/ExpandableSection.svelte";
    import type { PageData } from "./$types";

    let { data }: { data: PageData } = $props();

    const artist = $derived(data.artist);
    const albums = $derived(artist.albums ?? []);
    const topSongs = $derived(artist.songs ?? []);

    let radioLoading = $state(false);

    selectable(() => topSongs);

    async function playRadio() {
        radioLoading = true;
        try {
            player.startRadio(await api.getArtistRadioSeed(artist.id));
        } catch {
            toast.error("Failed to start radio");
        } finally {
            radioLoading = false;
        }
    }
</script>

<div class="p-4 md:p-6 space-y-8">
    <DetailHeader
        label="Artist"
        title={artist.name}
        src={artist.image_path ? api.getArtistImageUrl(artist.id) : undefined}
        icon={MicVocal}
        round
    >
        {#snippet actions()}
            <PlayButton label="Play {artist.name}" disabled={topSongs.length === 0} onclick={() => player.playQueue(topSongs, 0)} />
            {#if settings.radioEnabled}
                <button
                    onclick={playRadio}
                    disabled={radioLoading}
                    aria-label="Play {artist.name} radio"
                    class="p-3 @sm:px-5 border border-zinc-700 hover:bg-zinc-800 font-semibold rounded-full flex items-center gap-2 disabled:opacity-50 disabled:hover:bg-transparent"
                >
                    {#if radioLoading}
                        <LoaderCircle size={20} class="animate-spin" />
                    {:else}
                        <Radio size={20} />
                    {/if}
                    <span class="hidden @sm:inline">Radio</span>
                </button>
            {/if}
            <ShuffleButton songs={topSongs} />
            <SelectButton disabled={topSongs.length === 0} />
            <button
                onclick={() => favorites.toggleArtist(artist.id)}
                aria-label="Follow artist"
                aria-pressed={favorites.isArtistFollowed(artist.id)}
                class="p-3 hover:bg-zinc-800 rounded-full"
            >
                {#if favorites.isArtistFollowed(artist.id)}
                    <UserCheck size={22} class="text-emerald-500" />
                {:else}
                    <UserPlus size={22} class="text-zinc-400" />
                {/if}
            </button>
            <ShareButton label="Share artist" title={artist.name} path="/artists/{artist.id}" />
        {/snippet}
    </DetailHeader>

    {#if artist.bio}
        <section>
            <h3 class="text-xl font-bold mb-3">About</h3>
            <p class="text-zinc-400 max-w-3xl">{artist.bio}</p>
        </section>
    {/if}

    {#if topSongs.length > 0}
        {#key artist.id}
            <ExpandableSection title="Popular Tracks" items={topSongs} limit={5}>
                {#snippet children(items)}
                    <div class="space-y-1">
                        {#each items as song, i (song.id)}
                            <TrackRow {song} index={i} songs={topSongs} />
                        {/each}
                    </div>
                {/snippet}
            </ExpandableSection>
        {/key}
    {/if}

    {#if albums.length > 0}
        <section>
            <h3 class="text-xl font-bold mb-4">Albums</h3>
            <div class="grid grid-cols-2 md:grid-cols-3 lg:grid-cols-5 gap-4">
                {#each albums as album (album.id)}
                    <Card
                        title={album.title}
                        subtitle={album.year?.toString() || ""}
                        image={album.cover_path
                            ? api.getArtworkUrl(album.id, "album")
                            : undefined}
                        icon={Disc3}
                        href="/albums/{album.id}"
                    />
                {/each}
            </div>
        </section>
    {/if}
</div>
