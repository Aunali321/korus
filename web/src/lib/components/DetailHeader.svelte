<script lang="ts">
    import type { Component, Snippet } from "svelte";
    import Artwork from "./Artwork.svelte";

    let {
        label,
        title,
        description,
        src,
        icon,
        round = false,
        cover,
        heading,
        meta,
        actions,
    }: {
        label: string;
        title: string;
        description?: string;
        src?: string;
        icon?: Component;
        round?: boolean;
        cover?: Snippet;
        heading?: Snippet;
        meta?: Snippet;
        actions: Snippet;
    } = $props();
</script>

<!-- Laid out by the width it gets rather than the viewport: beside the
     sidebar on a tablet it is as narrow as a phone. -->
<div class="@container mb-6 md:mb-8">
    <header class="flex flex-col items-center gap-5 text-center @xl:flex-row @xl:items-end @xl:gap-6 @xl:text-left">
        <div class="relative group shrink-0">
            <Artwork
                {src}
                {icon}
                class="size-48 @xl:size-44 @3xl:size-56 shadow-xl {round ? 'rounded-full' : 'rounded-lg'}"
            />
            {@render cover?.()}
        </div>
        <div class="flex w-full min-w-0 flex-1 flex-col items-center gap-3 @xl:items-start">
            <p class="text-xs md:text-sm text-zinc-400 uppercase tracking-wider">{label}</p>
            {#if heading}
                {@render heading()}
            {:else}
                <h1 class="text-3xl @xl:text-4xl @4xl:text-5xl font-bold text-balance break-words">{title}</h1>
                {#if description}
                    <p class="text-zinc-400 line-clamp-3">{description}</p>
                {/if}
            {/if}
            {#if meta}
                <div
                    class="flex flex-wrap items-center justify-center gap-x-2 gap-y-1 text-sm text-zinc-400 @xl:justify-start"
                >
                    {@render meta()}
                </div>
            {/if}
            <div class="flex flex-wrap items-center justify-center gap-2 mt-1 @xl:justify-start md:gap-3">
                {@render actions()}
            </div>
        </div>
    </header>
</div>
