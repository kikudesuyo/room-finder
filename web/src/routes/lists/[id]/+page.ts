import { error } from '@sveltejs/kit';
import type { PageLoad } from './$types';

export const load: PageLoad = async ({ parent, params }) => {
	const { searches } = await parent();
	const search = searches.find((s) => s.id === Number(params.id));
	if (!search) error(404, 'リストなし');
	return { search };
};
