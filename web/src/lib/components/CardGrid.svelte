<script lang="ts" generics="T">
    import type { Snippet } from "svelte";
    import InfiniteList from "./InfiniteList.svelte";

    const MIN_CARD_WIDTH = 160;
    const GAP = 16;

    let {
        items,
        getKey,
        onend,
        children: card,
    }: {
        items: T[];
        getKey: (item: T) => string | number;
        onend: () => void;
        children: Snippet<[T]>;
    } = $props();

    let width = $state(0);

    const columns = $derived(Math.max(2, Math.floor((width + GAP) / (MIN_CARD_WIDTH + GAP))));

    const rows = $derived.by(() => {
        const result: T[][] = [];
        for (let i = 0; i < items.length; i += columns) {
            result.push(items.slice(i, i + columns));
        }
        return result;
    });
</script>

<div bind:clientWidth={width} class="h-full">
    {#if width > 0}
        <InfiniteList items={rows} getKey={(row) => getKey(row[0])} {onend}>
            {#snippet children(row)}
                <div class="grid gap-4 pb-4" style:grid-template-columns="repeat({columns}, minmax(0, 1fr))">
                    {#each row as item (getKey(item))}
                        {@render card(item)}
                    {/each}
                </div>
            {/snippet}
        </InfiniteList>
    {/if}
</div>
