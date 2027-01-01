import { redirect } from '@sveltejs/kit';
import type { LayoutServerLoad } from './$types';
import { loadList } from '$lib/server/load-list';
import type { Search } from '$lib/types';

export const load: LayoutServerLoad = async ({ parent, fetch }) => {
	const { authenticated } = await parent();
	if (!authenticated) redirect(303, '/login');
	return { searches: await loadList<Search>(fetch, '/api/searches') };
};
