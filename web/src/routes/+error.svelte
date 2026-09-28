<script lang="ts">
    import { page } from "$app/state";
    import { invalidateAll } from "$app/navigation";
    import CircleAlert from "@lucide/svelte/icons/circle-alert";
    import SearchX from "@lucide/svelte/icons/search-x";
    import Lock from "@lucide/svelte/icons/lock";
    import Home from "@lucide/svelte/icons/home";
    import RotateCw from "@lucide/svelte/icons/rotate-cw";

    let retrying = $state(false);

    const notFound = $derived(page.status === 404);
    const forbidden = $derived(page.status === 403);
    const retryable = $derived(page.status >= 500);

    const title = $derived(
        notFound ? "Not found" : forbidden ? "You can't open this" : "Something went wrong",
    );
    // A route that exists carries its own message; an unknown path only has
    // SvelteKit's generic one.
    const detail = $derived(
        notFound && page.route.id === null ? "This page doesn't exist." : page.error?.message,
    );

    async function retry() {
        retrying = true;
        try {
            await invalidateAll();
        } finally {
            retrying = false;
        }
    }
</script>

<div class="min-h-full flex items-center justify-center p-6 py-16">
    <div class="content max-w-md text-center">
        <div class="w-16 h-16 mx-auto mb-6 rounded-full bg-zinc-900 border border-zinc-800 flex items-center justify-center">
            {#if notFound}
                <SearchX size={28} class="text-zinc-400" />
            {:else if forbidden}
                <Lock size={28} class="text-zinc-400" />
            {:else}
                <CircleAlert size={28} class="text-red-400" />
            {/if}
        </div>
        <p class="text-sm text-zinc-500 uppercase tracking-wider">Error {page.status}</p>
        <h1 class="text-2xl md:text-3xl font-bold mt-2">{title}</h1>
        {#if detail}
            <p class="text-zinc-400 mt-3">{detail}</p>
        {/if}
        <div class="flex flex-wrap items-center justify-center gap-3 mt-8">
            {#if retryable}
                <button
                    onclick={retry}
                    disabled={retrying}
                    class="px-5 py-2.5 bg-emerald-500 hover:bg-emerald-600 text-black font-semibold rounded-full flex items-center gap-2 disabled:opacity-50"
                >
                    <RotateCw size={18} class={retrying ? "animate-spin" : ""} />
                    Try again
                </button>
            {/if}
            <a
                href="/"
                class="px-5 py-2.5 rounded-full flex items-center gap-2 font-semibold {!retryable
                    ? 'bg-emerald-500 hover:bg-emerald-600 text-black'
                    : 'text-zinc-300 hover:text-white hover:bg-zinc-800'}"
            >
                <Home size={18} />
                Go home
            </a>
        </div>
    </div>
</div>

<style>
    .content {
        animation: fade-up var(--dur-slow) var(--ease-out-expo) both;
    }
</style>
