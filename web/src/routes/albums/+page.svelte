<script lang="ts">
    import Disc3 from "@lucide/svelte/icons/disc-3";
    import { api } from "$lib/api";
    import { browse } from "$lib/stores/browse.svelte";
    import Card from "$lib/components/Card.svelte";
    import CardGrid from "$lib/components/CardGrid.svelte";
    import PagedView from "$lib/components/PagedView.svelte";
    import BrowseToolbar from "$lib/components/BrowseToolbar.svelte";
    import { countLabel, getAlbumSubtitle } from "$lib/types";
    import type { PageData } from "./$types";

    let { data }: { data: PageData } = $props();

    const albums = $derived(data.albums);
</script>

<div class="flex-1 min-h-0 flex flex-col gap-4 p-4 md:p-6">
    <div>
        <h2 class="text-2xl md:text-3xl font-bold mb-1">Albums</h2>
        <p class="text-zinc-400 text-sm md:text-base min-h-[1.5em]">
            {#if albums.total !== null}
                {countLabel(albums.total, "album")}{data.query.q ? " matching" : ""}
            {/if}
        </p>
    </div>

    <BrowseToolbar browser={browse.albums} query={data.query} noun="albums" />

    <PagedView pager={albums} noun="albums">
        <CardGrid items={albums.items} getKey={(album) => album.id} onend={albums.more}>
            {#snippet children(album)}
                <Card
                    title={album.title}
                    subtitle={getAlbumSubtitle(album)}
                    image={album.cover_path ? api.getArtworkUrl(album.id, "album") : undefined}
                    icon={Disc3}
                    href="/albums/{album.id}"
                />
            {/snippet}
        </CardGrid>
        {#snippet empty()}
            <p>{data.query.q ? `No albums match "${data.query.q}"` : "No albums in library"}</p>
        {/snippet}
    </PagedView>
</div>
