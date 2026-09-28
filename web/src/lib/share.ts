import { toast } from './stores/toast.svelte';
import type { Song } from './types';

export const songPath = (song: Song) => `/albums/${song.album_id}?song=${song.id}`;

// share offers a link to this app's page at `path` through the system share
// sheet, and copies it when there is no sheet or the sheet cannot take it.
export async function share(title: string, path: string): Promise<void> {
    const url = location.origin + path;
    if (navigator.share) {
        try {
            await navigator.share({ title, url });
            return;
        } catch (err) {
            if (err instanceof DOMException && err.name === 'AbortError') return;
        }
    }
    try {
        await navigator.clipboard.writeText(url);
        toast.success('Link copied');
    } catch {
        toast.error("Couldn't copy the link");
    }
}
