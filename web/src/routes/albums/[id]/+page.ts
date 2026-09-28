import { albumDetailCache } from '$lib/stores/pageData.svelte';
import type { PageLoad } from './$types';

export const load: PageLoad = async ({ params, depends }) => {
    const id = albumDetailCache.parseId(params.id);
    depends(`app:album-${id}`);
    const album = await albumDetailCache.load(id);
    return { album };
};
