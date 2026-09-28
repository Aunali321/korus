<script lang="ts">
    import type { Component } from "svelte";
    import Play from "@lucide/svelte/icons/play";
    import Artwork from "./Artwork.svelte";

    let {
        title,
        subtitle,
        image,
        icon,
        href,
        rounded = false,
        onPlay,
    }: {
        title: string;
        subtitle?: string;
        image?: string;
        icon?: Component;
        href?: string;
        rounded?: boolean;
        onPlay?: () => void;
    } = $props();
</script>

{#snippet body()}
    <div class="relative mb-3">
        <Artwork
            src={image}
            {icon}
            class="w-full aspect-square {rounded ? 'rounded-full' : 'rounded-lg'}"
        />
        {#if onPlay}
            <span
                aria-hidden="true"
                class="play-fab absolute bottom-2 right-2 w-12 h-12 bg-emerald-500 rounded-full flex items-center justify-center text-black shadow-[0_10px_22px_-10px_rgba(16,185,129,0.7)]"
            >
                <Play size={20} fill="currentColor" class="ml-0.5" />
            </span>
        {/if}
    </div>
    <h4
        class="font-semibold text-sm mb-1 truncate {rounded
            ? 'text-center'
            : ''}"
    >
        {title}
    </h4>
    {#if subtitle}
        <p
            class="text-xs text-zinc-400 truncate {rounded
                ? 'text-center'
                : ''}"
        >
            {subtitle}
        </p>
    {/if}
{/snippet}

{#if href}
    <a {href} class="card group rounded-lg p-4 block">
        {@render body()}
    </a>
{:else}
    <div class="card group relative rounded-lg p-4">
        {@render body()}
        <button onclick={onPlay} aria-label="Play {title}" class="absolute inset-0 rounded-lg"></button>
    </div>
{/if}

<style>
    .card {
        background-color: rgba(24, 24, 27, 0.5);
        border: 1px solid rgb(39 39 42);
        cursor: pointer;
        transition:
            background-color var(--dur-base) var(--ease-soft),
            border-color var(--dur-base) var(--ease-soft);
    }
    .card:hover {
        background-color: rgb(39 39 42);
        border-color: rgb(63 63 70);
    }
    .play-fab {
        opacity: 0;
        transform: translateY(6px);
        transition:
            opacity 220ms var(--ease-out-expo),
            transform 220ms var(--ease-out-expo);
        will-change: transform, opacity;
    }
    .card:hover .play-fab,
    .card:focus-visible .play-fab,
    .card:has(:focus-visible) .play-fab {
        opacity: 1;
        transform: translateY(0);
    }
</style>
