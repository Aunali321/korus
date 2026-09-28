<script lang="ts" generics="T">
    import type { Snippet } from "svelte";

    let {
        title,
        items,
        limit,
        children,
    }: {
        title: string;
        items: T[];
        limit: number;
        children: Snippet<[T[]]>;
    } = $props();

    let expanded = $state(false);

    const id = $props.id();
    const visible = $derived(expanded ? items : items.slice(0, limit));
</script>

<section>
    <div class="flex items-center justify-between mb-4">
        <h3 class="text-xl font-bold">{title}</h3>
        {#if items.length > limit}
            <button
                onclick={() => (expanded = !expanded)}
                aria-expanded={expanded}
                aria-controls={id}
                class="text-sm text-zinc-400 hover:text-white"
            >
                {expanded ? "Show less" : `See all ${items.length}`}
            </button>
        {/if}
    </div>
    <div {id}>
        {@render children(visible)}
    </div>
</section>
