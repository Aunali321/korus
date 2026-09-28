import { browse } from '$lib/stores/browse.svelte';
import type { PageLoad } from './$types';

export const load: PageLoad = ({ url }) => {
    const query = browse.albums.parse(url.searchParams);
    return { query, albums: browse.albums.open(query) };
};
