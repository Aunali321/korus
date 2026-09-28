<script lang="ts">
    import MicVocal from "@lucide/svelte/icons/mic-vocal";
    import { api } from "$lib/api";
    import { browse } from "$lib/stores/browse.svelte";
    import Card from "$lib/components/Card.svelte";
    import CardGrid from "$lib/components/CardGrid.svelte";
    import PagedView from "$lib/components/PagedView.svelte";
    import BrowseToolbar from "$lib/components/BrowseToolbar.svelte";
    import { countLabel } from "$lib/types";
    import type { PageData } from "./$types";

    let { data }: { data: PageData } = $props();

    const artists = $derived(data.artists);
</script>

<div class="flex-1 min-h-0 flex flex-col gap-4 p-4 md:p-6">
    <div>
        <h2 class="text-2xl md:text-3xl font-bold mb-1">Artists</h2>
        <p class="text-zinc-400 text-sm md:text-base min-h-[1.5em]">
            {#if artists.total !== null}
                {countLabel(artists.total, "artist")}{data.query.q ? " matching" : ""}
            {/if}
        </p>
    </div>

    <BrowseToolbar browser={browse.artists} query={data.query} noun="artists" />

    <PagedView pager={artists} noun="artists">
        <CardGrid items={artists.items} getKey={(artist) => artist.id} onend={artists.more}>
            {#snippet children(artist)}
                <Card
                    title={artist.name}
                    subtitle="Artist"
                    image={artist.image_path ? api.getArtistImageUrl(artist.id) : undefined}
                    icon={MicVocal}
                    href="/artists/{artist.id}"
                    rounded
                />
            {/snippet}
        </CardGrid>
        {#snippet empty()}
            <p>{data.query.q ? `No artists match "${data.query.q}"` : "No artists in library"}</p>
        {/snippet}
    </PagedView>
</div>
