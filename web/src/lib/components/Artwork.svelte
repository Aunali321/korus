<script lang="ts">
    import type { Component } from "svelte";
    import Music from "@lucide/svelte/icons/music";

    let {
        src,
        alt = "",
        icon: Icon = Music,
        class: className = "",
    }: {
        src?: string;
        alt?: string;
        icon?: Component;
        class?: string;
    } = $props();

    // Remembering the failed URL, not a flag, lets a new src try again.
    let failed = $state<string>();
    const shown = $derived(src !== undefined && failed !== src);
</script>

<div
    class="relative shrink-0 overflow-hidden bg-zinc-800 {className}"
    role={!shown && alt ? "img" : undefined}
    aria-label={!shown && alt ? alt : undefined}
>
    {#if shown}
        <img
            {src}
            {alt}
            loading="lazy"
            onerror={() => (failed = src)}
            class="absolute inset-0 size-full object-cover"
        />
    {:else}
        <Icon aria-hidden="true" class="absolute inset-0 m-auto size-2/5 max-w-24 max-h-24 text-zinc-600" />
    {/if}
</div>
