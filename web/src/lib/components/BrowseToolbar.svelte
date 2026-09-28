<script lang="ts" generics="S extends string">
    import { untrack } from "svelte";
    import { goto } from "$app/navigation";
    import { page } from "$app/state";
    import SearchIcon from "@lucide/svelte/icons/search";
    import X from "@lucide/svelte/icons/x";
    import ArrowUpNarrowWide from "@lucide/svelte/icons/arrow-up-narrow-wide";
    import ArrowDownWideNarrow from "@lucide/svelte/icons/arrow-down-wide-narrow";
    import type { Browser } from "$lib/stores/browse.svelte";
    import type { BrowseQuery } from "$lib/types";

    const FILTER_DELAY = 250;

    let {
        browser,
        query,
        noun,
    }: {
        browser: Browser<S>;
        query: BrowseQuery<S>;
        noun: string;
    } = $props();

    const id = $props.id();
    let text = $state(untrack(() => query.q));
    let timer: ReturnType<typeof setTimeout> | undefined;

    // Back/forward can change the filter under the input; typing only changes
    // it through the URL, so an equal trimmed value means nothing to sync.
    $effect(() => {
        const q = query.q;
        if (untrack(() => text.trim()) !== q) text = q;
    });

    $effect(() => () => clearTimeout(timer));

    function apply(next: BrowseQuery<S>) {
        clearTimeout(timer);
        goto(page.url.pathname + browser.search(next), {
            replaceState: true,
            keepFocus: true,
            noScroll: true,
        });
    }

    function filter() {
        clearTimeout(timer);
        timer = setTimeout(() => apply({ ...query, q: text.trim() }), FILTER_DELAY);
    }

    function clearFilter() {
        text = "";
        apply({ ...query, q: "" });
    }

    function sortBy(sort: S) {
        apply({ sort, order: browser.defaultOrder(sort), q: text.trim() });
    }

    function flipOrder() {
        apply({ ...query, order: query.order === "asc" ? "desc" : "asc", q: text.trim() });
    }
</script>

<div class="flex flex-col sm:flex-row gap-2 sm:items-center">
    <div class="relative flex-1 sm:max-w-sm">
        <SearchIcon size={18} class="absolute left-3 top-1/2 -translate-y-1/2 text-zinc-400 pointer-events-none" />
        <input
            type="text"
            bind:value={text}
            oninput={filter}
            onkeydown={(e) => e.key === "Enter" && apply({ ...query, q: text.trim() })}
            aria-label="Filter {noun}"
            placeholder="Filter {noun}"
            class="w-full pl-10 pr-10 py-2 rounded-full text-sm focus:outline-none focus:ring-2 focus:ring-emerald-500"
        />
        {#if text}
            <button
                onclick={clearFilter}
                aria-label="Clear filter"
                class="absolute right-1.5 top-1/2 -translate-y-1/2 p-1.5 rounded-full text-zinc-400 hover:text-zinc-100 hover:bg-zinc-700"
            >
                <X size={16} />
            </button>
        {/if}
    </div>
    <div class="flex items-center gap-1">
        <label for="{id}-sort" class="text-sm text-zinc-400 pr-1">Sort</label>
        <select
            id="{id}-sort"
            value={query.sort}
            onchange={(e) => sortBy(e.currentTarget.value as S)}
            class="py-2 pl-3 pr-9 rounded-full text-sm focus:outline-none focus:ring-2 focus:ring-emerald-500"
        >
            {#each Object.entries(browser.sorts) as [key, label] (key)}
                <option value={key}>{label}</option>
            {/each}
        </select>
        <button
            onclick={flipOrder}
            aria-label={query.order === "asc" ? "Sort descending" : "Sort ascending"}
            title={query.order === "asc" ? "Ascending" : "Descending"}
            class="p-2 rounded-full text-zinc-400 hover:text-zinc-100 hover:bg-zinc-800"
        >
            {#if query.order === "asc"}
                <ArrowUpNarrowWide size={20} />
            {:else}
                <ArrowDownWideNarrow size={20} />
            {/if}
        </button>
    </div>
</div>
