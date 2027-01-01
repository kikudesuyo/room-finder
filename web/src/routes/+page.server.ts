import { redirect } from '@sveltejs/kit';
import type { PageServerLoad } from './$types';
import { loadList } from '$lib/server/load-list';
import type { Offer, Search } from '$lib/types';

export const load: PageServerLoad = async ({ parent, fetch, url }) => {
	const { authenticated } = await parent();
	if (!authenticated) redirect(303, '/login');

	const searches = await loadList<Search>(fetch, '/api/searches');
	const requested = Number(url.searchParams.get('search'));
	// 指定がなければ、いちばん新しい条件を開く
	const selected =
		searches.find((s) => s.id === requested) ??
		[...searches].sort((a, b) => b.id - a.id)[0] ??
		null;
	const offers = selected
		? await loadList<Offer>(fetch, `/api/searches/${selected.id}/offers`)
		: [];
	return { searches, selected, offers, now: Date.now() };
};
