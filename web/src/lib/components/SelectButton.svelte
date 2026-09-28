<script lang="ts">
    import ListChecks from "@lucide/svelte/icons/list-checks";
    import { selection } from "$lib/stores/selection.svelte";

    let { disabled = false }: { disabled?: boolean } = $props();
</script>

<button
    onclick={() => (selection.active ? selection.clear() : selection.start())}
    {disabled}
    aria-pressed={selection.active}
    aria-label="Select tracks"
    title="Select tracks"
    class="p-3 hover:bg-zinc-800 rounded-full disabled:opacity-50 disabled:hover:bg-transparent {selection.active
        ? 'text-emerald-400'
        : 'text-zinc-400 hover:text-zinc-100'}"
>
    <ListChecks size={22} />
</button>
