import { artistDetailCache } from '$lib/stores/pageData.svelte';
import type { PageLoad } from './$types';

export const load: PageLoad = async ({ params, depends }) => {
    const id = artistDetailCache.parseId(params.id);
    depends(`app:artist-${id}`);
    const artist = await artistDetailCache.load(id);
    return { artist };
};
