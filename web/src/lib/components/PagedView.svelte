<script lang="ts" generics="T">
    import { untrack, type Snippet } from "svelte";
    import LoaderCircle from "@lucide/svelte/icons/loader-circle";
    import type { Pager } from "$lib/stores/pager.svelte";

    let {
        pager,
        noun,
        empty,
        children,
    }: {
        pager: Pager<T>;
        noun: string;
        empty: Snippet;
        children: Snippet;
    } = $props();

    $effect(() => {
        const current = pager;
        untrack(current.more);
    });
</script>

{#snippet retry(message: string)}
    <p>{message}</p>
    <button
        onclick={pager.retry}
        class="px-4 py-1.5 rounded-full text-sm text-zinc-100 bg-zinc-800 hover:bg-zinc-700"
    >
        Try again
    </button>
{/snippet}

{#if pager.items.length > 0}
    <div class="flex-1 min-h-0">
        {@render children()}
    </div>
    {#if pager.loading}
        <div role="status" class="flex items-center justify-center gap-2 py-3 text-sm text-zinc-400">
            <LoaderCircle size={16} class="animate-spin" />
            Loading more {noun}...
        </div>
    {:else if pager.failed}
        <div class="flex items-center justify-center gap-3 py-2 text-sm text-zinc-400">
            {@render retry(`Couldn't load more ${noun}`)}
        </div>
    {/if}
{:else if pager.failed}
    <div class="text-center py-12 text-zinc-500 space-y-3">
        {@render retry(`Couldn't load ${noun}`)}
    </div>
{:else if pager.done}
    <div class="text-center py-12 text-zinc-500">
        {@render empty()}
    </div>
{:else}
    <div role="status" class="flex items-center justify-center gap-2 py-12 text-zinc-400">
        <LoaderCircle size={18} class="animate-spin" />
        Loading {noun}...
    </div>
{/if}
