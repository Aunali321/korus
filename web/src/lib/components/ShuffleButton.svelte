<script lang="ts">
    import Shuffle from "@lucide/svelte/icons/shuffle";
    import type { Song } from "$lib/types";
    import { player } from "$lib/stores/player.svelte";

    let { songs }: { songs: Song[] } = $props();
</script>

<button
    onclick={() => player.playShuffled(songs)}
    disabled={songs.length === 0}
    aria-label="Shuffle play"
    title="Shuffle play"
    class="p-3 hover:bg-zinc-800 rounded-full text-zinc-400 hover:text-zinc-100 disabled:opacity-50 disabled:hover:bg-transparent disabled:hover:text-zinc-400"
>
    <Shuffle size={22} />
</button>
