import { playlistDetailCache } from '$lib/stores/pageData.svelte';
import type { PageLoad } from './$types';

export const load: PageLoad = async ({ params, depends }) => {
    const id = playlistDetailCache.parseId(params.id);
    depends(`app:playlist-${id}`);
    const playlist = await playlistDetailCache.load(id);
    return { playlist };
};
