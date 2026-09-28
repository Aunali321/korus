<script lang="ts">
    import { navigating } from "$app/state";
</script>

{#if navigating.to}
    <div
        role="progressbar"
        aria-label="Loading page"
        class="progress fixed top-0 inset-x-0 z-[60] h-0.5 overflow-hidden pointer-events-none"
    >
        <div class="h-full w-1/3 bg-gradient-to-r from-emerald-400 to-cyan-400"></div>
    </div>
{/if}

<style>
    /* Cached routes resolve within a frame or two; the delay keeps the bar
       from flashing on those and shows it only for loads that actually wait. */
    .progress {
        animation: fade-in var(--dur-base) var(--ease-soft) 150ms both;
    }
    .progress > div {
        animation: slide 1.1s var(--ease-soft) infinite;
    }
    @media (prefers-reduced-motion: reduce) {
        .progress > div {
            width: 100%;
            animation: none;
        }
    }
    @keyframes slide {
        from { transform: translateX(-100%); }
        to { transform: translateX(300%); }
    }
</style>
