import { browse } from '$lib/stores/browse.svelte';
import type { PageLoad } from './$types';

export const load: PageLoad = ({ url }) => {
    const query = browse.songs.parse(url.searchParams);
    return { query, songs: browse.songs.open(query) };
};
