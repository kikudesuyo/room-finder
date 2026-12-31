import { error, redirect } from '@sveltejs/kit';
import type { PageServerLoad } from './$types';
import type { Offer, Search } from '$lib/types';

async function loadList<T>(fetchFn: typeof fetch, path: string): Promise<T[]> {
	const response = await fetchFn(path);
	if (response.status === 401) redirect(303, '/login');
	if (!response.ok) error(503, 'データの取得に失敗');
	const body = (await response.json()) as { data_list?: T[] | null };
	return body.data_list ?? [];
}

export const load: PageServerLoad = async ({ parent, fetch, url }) => {
	const { authenticated } = await parent();
	if (!authenticated) redirect(303, '/login');

	const searches = await loadList<Search>(fetch, '/api/searches');
	const requested = Number(url.searchParams.get('search'));
	const selected =
		searches.length === 1 ? searches[0] : (searches.find((s) => s.id === requested) ?? null);
	const offers = selected
		? await loadList<Offer>(fetch, `/api/searches/${selected.id}/offers`)
		: [];
	return { searches, selected, offers };
};
