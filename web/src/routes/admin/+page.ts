import { redirect } from '@sveltejs/kit';
import { auth } from '$lib/stores/auth.svelte';
import type { PageLoad } from './$types';

export const load: PageLoad = async ({ parent }) => {
    await parent();
    if (!auth.isAdmin) throw redirect(307, '/');
};
