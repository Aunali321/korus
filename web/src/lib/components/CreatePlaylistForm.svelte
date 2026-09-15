<script lang="ts">
    import { invalidate } from "$app/navigation";
    import { api } from "$lib/api";
    import { toast } from "$lib/stores/toast.svelte";
    import { playlistsCache } from "$lib/stores/pageData.svelte";
    import type { Playlist } from "$lib/types";

    let {
        songIds = [],
        oncreated,
    }: {
        songIds?: number[];
        oncreated: (playlist: Playlist) => void;
    } = $props();

    let name = $state("");
    let creating = $state(false);

    async function create(e: SubmitEvent) {
        e.preventDefault();
        if (!name.trim()) return;
        creating = true;
        try {
            const playlist = await api.createPlaylist(name.trim(), songIds);
            if (playlistsCache.data) {
                playlistsCache.set([playlist, ...playlistsCache.data]);
            }
            await invalidate("app:playlists");
            name = "";
            toast.success("Playlist created");
            oncreated(playlist);
        } catch {
            toast.error("Failed to create playlist");
        } finally {
            creating = false;
        }
    }
</script>

<form onsubmit={create} class="flex gap-2 max-w-md">
    <input
        type="text"
        bind:value={name}
        placeholder="Playlist name"
        aria-label="Playlist name"
        {@attach (input) => input.focus()}
        class="flex-1 min-w-0 px-4 py-2 bg-zinc-800 border border-zinc-700 rounded-lg focus:outline-none focus:ring-2 focus:ring-emerald-500"
    />
    <button
        type="submit"
        disabled={creating || !name.trim()}
        class="px-4 py-2 bg-emerald-500 hover:bg-emerald-600 disabled:opacity-50 text-black font-medium rounded-lg"
    >
        {creating ? "Creating..." : "Create"}
    </button>
</form>
