<script lang="ts">
    import { countLabel } from "$lib/types";
    import { goto } from "$app/navigation";
    import Trash2 from "@lucide/svelte/icons/trash-2";
    import Edit2 from "@lucide/svelte/icons/edit-2";
    import Clock from "@lucide/svelte/icons/clock";
    import Upload from "@lucide/svelte/icons/upload";
    import ListMusic from "@lucide/svelte/icons/list-music";
    import { api } from "$lib/api";
    import { player } from "$lib/stores/player.svelte";
    import { toast } from "$lib/stores/toast.svelte";
    import { auth } from "$lib/stores/auth.svelte";
    import { playlists } from "$lib/stores/playlists.svelte";
    import DetailHeader from "$lib/components/DetailHeader.svelte";
    import PlayButton from "$lib/components/PlayButton.svelte";
    import ShareButton from "$lib/components/ShareButton.svelte";
    import ShuffleButton from "$lib/components/ShuffleButton.svelte";
    import SelectButton from "$lib/components/SelectButton.svelte";
    import PlaylistEditForm from "$lib/components/PlaylistEditForm.svelte";
    import PlaylistTracks from "$lib/components/PlaylistTracks.svelte";
    import type { PageData } from "./$types";

    let { data }: { data: PageData } = $props();

    let editing = $state(false);
    let coverFileInput = $state<HTMLInputElement | null>(null);
    let uploadingCover = $state(false);

    const playlist = $derived(data.playlist);
    const songs = $derived(playlist.songs ?? []);
    const owned = $derived(auth.owns(playlist.owner.id));

    async function handleCoverUpload(e: Event) {
        const input = e.target as HTMLInputElement;
        const file = input.files?.[0];
        if (!file) return;

        uploadingCover = true;
        try {
            const result = await api.uploadPlaylistCover(playlist.id, file);
            await playlists.changed({ ...playlist, cover_path: result.cover_path });
            toast.success("Cover updated");
        } catch {
            toast.error("Failed to upload cover");
        } finally {
            uploadingCover = false;
            input.value = "";
        }
    }

    async function deletePlaylist() {
        if (!confirm("Delete this playlist?")) return;
        try {
            await api.deletePlaylist(playlist.id);
            playlists.removed(playlist.id);
            toast.success("Playlist deleted");
            goto("/playlists");
        } catch {
            toast.error("Failed to delete playlist");
        }
    }


</script>

<div class="p-4 md:p-6">
    <DetailHeader
        label="Playlist"
        title={playlist.name}
        description={playlist.description}
        src={api.getPlaylistArtworkUrl(playlist)}
        icon={ListMusic}
        heading={editing ? editor : undefined}
        cover={editing ? coverUpload : undefined}
    >
        {#snippet meta()}
            {#if !owned}
                <span>By <span class="text-zinc-100">{playlist.owner.username}</span></span>
                <span aria-hidden="true">•</span>
            {/if}
            <span>{countLabel(songs.length, "song")}</span>
            {#if playlist.public}
                <span class="px-2 py-0.5 bg-emerald-500/20 text-emerald-400 rounded text-xs">Public</span>
            {/if}
        {/snippet}
        {#snippet actions()}
            <PlayButton label="Play playlist" disabled={songs.length === 0} onclick={() => player.playQueue(songs, 0)} />
            <ShuffleButton {songs} />
            <SelectButton disabled={songs.length === 0} />
            {#if owned}
                <button
                    onclick={() => (editing = true)}
                    disabled={editing}
                    aria-label="Edit playlist"
                    class="p-3 hover:bg-zinc-800 rounded-full disabled:opacity-50 disabled:hover:bg-transparent"
                >
                    <Edit2 size={20} class="text-zinc-400" />
                </button>
                <button
                    onclick={deletePlaylist}
                    aria-label="Delete playlist"
                    class="p-3 hover:bg-zinc-800 rounded-full"
                >
                    <Trash2 size={20} class="text-zinc-400 hover:text-red-400" />
                </button>
            {/if}
            {#if playlist.public || owned}
                <ShareButton label="Share playlist" title={playlist.name} path="/playlists/{playlist.id}" />
            {/if}
        {/snippet}
    </DetailHeader>

    {#snippet editor()}
        <PlaylistEditForm {playlist} onclose={() => (editing = false)} />
    {/snippet}

    {#snippet coverUpload()}
        <button
            onclick={() => coverFileInput?.click()}
            disabled={uploadingCover}
            aria-label="Upload cover"
            class="cover-upload absolute inset-0 bg-black/60 opacity-0 group-hover:opacity-100 focus-visible:opacity-100 transition-opacity flex items-center justify-center rounded-lg"
        >
            <div class="text-center">
                {#if uploadingCover}
                    <div class="text-sm">Uploading...</div>
                {:else}
                    <Upload size={32} class="mx-auto mb-2" />
                    <span class="text-sm">Upload Cover</span>
                {/if}
            </div>
        </button>
        <input
            bind:this={coverFileInput}
            type="file"
            accept="image/*"
            class="hidden"
            onchange={handleCoverUpload}
        />
    {/snippet}

    {#if songs.length > 0}
        <div class="border-b border-zinc-800 pb-2 mb-2 flex items-center text-xs text-zinc-500 uppercase tracking-wider px-3 {owned ? 'pl-11' : ''}">
            <span class="w-10">#</span>
            <span class="flex-1">Title</span>
            <Clock size={14} class="mr-3" />
        </div>
        {#key playlist.id}
            <PlaylistTracks {playlist} {songs} {owned} />
        {/key}
    {:else}
        <div class="text-center py-12 text-zinc-500">
            <p>This playlist is empty</p>
            <p class="text-sm mt-1">Add songs from the library or search</p>
        </div>
    {/if}
</div>

<style>
    @media (hover: none) {
        .cover-upload {
            opacity: 1;
        }
    }
</style>
