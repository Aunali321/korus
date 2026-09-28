import { browse } from '$lib/stores/browse.svelte';
import type { PageLoad } from './$types';

export const load: PageLoad = ({ url }) => {
    const query = browse.artists.parse(url.searchParams);
    return { query, artists: browse.artists.open(query) };
};
