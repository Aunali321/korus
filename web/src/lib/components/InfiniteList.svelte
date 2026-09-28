<script lang="ts" generics="T">
    import { untrack, type Snippet } from "svelte";
    import { VList, type VListHandle } from "virtua/svelte";

    // The next page is requested once less than this many viewports of
    // content remain below the visible part.
    const PREFETCH_VIEWPORTS = 2;

    let {
        items,
        getKey,
        onend,
        children: row,
    }: {
        items: T[];
        getKey: (item: T, index: number) => string | number;
        onend: () => void;
        children: Snippet<[T, number]>;
    } = $props();

    let list = $state<VListHandle>();

    function check() {
        if (!list) return;
        const viewport = list.getViewportSize();
        const remaining = list.getScrollSize() - list.getScrollOffset() - viewport;
        if (remaining < viewport * PREFETCH_VIEWPORTS) untrack(onend);
    }

    // A page that does not fill the viewport never scrolls, so the length
    // change is checked as well.
    $effect(() => {
        void items.length;
        check();
    });
</script>

<VList bind:this={list} data={items} {getKey} onscroll={check} style="height: 100%;">
    {#snippet children(item, index)}
        {@render row(item, index)}
    {/snippet}
</VList>
