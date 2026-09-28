<script lang="ts">
    import { untrack } from "svelte";
    import { api } from "$lib/api";
    import { playlists } from "$lib/stores/playlists.svelte";
    import { toast } from "$lib/stores/toast.svelte";
    import type { Playlist } from "$lib/types";

    let { playlist, onclose }: { playlist: Playlist; onclose: () => void } = $props();

    const id = $props.id();
    let name = $state(untrack(() => playlist.name));
    let description = $state(untrack(() => playlist.description ?? ""));
    let isPublic = $state(untrack(() => playlist.public));
    let saving = $state(false);

    function cancelOnEscape(e: KeyboardEvent) {
        if (e.key === "Escape") onclose();
    }

    async function save(e: SubmitEvent) {
        e.preventDefault();
        if (!name.trim()) return;
        saving = true;
        try {
            // The response carries the playlist without its songs.
            const updated = await api.updatePlaylist(playlist.id, name.trim(), description.trim(), isPublic);
            await playlists.changed({ ...playlist, ...updated });
            toast.success("Playlist updated");
            onclose();
        } catch {
            toast.error("Failed to update playlist");
        } finally {
            saving = false;
        }
    }
</script>

<form onsubmit={save} class="flex flex-col gap-3 mt-2 mb-4 w-full max-w-xl">
    <input
        type="text"
        bind:value={name}
        aria-label="Playlist name"
        onkeydown={cancelOnEscape}
        required
        class="text-2xl md:text-3xl font-bold bg-transparent border-0 border-b border-zinc-600 px-0 focus:ring-0 focus:outline-none focus:border-emerald-500"
    />
    <textarea
        bind:value={description}
        aria-label="Playlist description"
        onkeydown={cancelOnEscape}
        placeholder="Add a description"
        rows="2"
        class="text-sm rounded-lg resize-none focus:ring-1"
    ></textarea>
    <div class="flex items-center gap-3">
        <button
            type="button"
            role="switch"
            aria-checked={isPublic}
            aria-labelledby="{id}-public"
            aria-describedby="{id}-public-hint"
            onclick={() => (isPublic = !isPublic)}
            class="relative w-12 h-6 rounded-full transition-colors shrink-0 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-emerald-500 focus-visible:ring-offset-2 focus-visible:ring-offset-zinc-900 {isPublic
                ? 'bg-emerald-500'
                : 'bg-zinc-700'}"
        >
            <span
                class="absolute top-1 left-1 w-4 h-4 bg-white rounded-full transition-transform {isPublic ? 'translate-x-6' : ''}"
            ></span>
        </button>
        <p class="text-sm">
            <span id="{id}-public">Public</span>
            <span id="{id}-public-hint" class="text-zinc-400">
                {isPublic ? "Anyone on this server can find and play it" : "Only you can see it"}
            </span>
        </p>
    </div>
    <div class="flex gap-2">
        <button
            type="submit"
            disabled={saving || !name.trim()}
            class="px-4 py-1.5 bg-emerald-500 hover:bg-emerald-600 text-black text-sm font-semibold rounded-full disabled:opacity-50"
        >{saving ? "Saving..." : "Save"}</button>
        <button
            type="button"
            onclick={onclose}
            class="px-4 py-1.5 text-zinc-400 hover:text-zinc-100 hover:bg-zinc-800 text-sm rounded-full"
        >Cancel</button>
    </div>
</form>
