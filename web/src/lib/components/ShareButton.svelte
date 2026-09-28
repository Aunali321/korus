<script lang="ts">
    import Share2 from "@lucide/svelte/icons/share-2";
    import { share } from "$lib/share";

    let { label, title, path }: { label: string; title: string; path: string } = $props();
</script>

<button
    onclick={() => share(title, path)}
    aria-label={label}
    title={label}
    class="p-3 hover:bg-zinc-800 rounded-full text-zinc-400 hover:text-zinc-100"
>
    <Share2 size={22} />
</button>
