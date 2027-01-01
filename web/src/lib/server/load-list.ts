import { error, redirect } from '@sveltejs/kit';

export async function loadList<T>(fetchFn: typeof fetch, path: string): Promise<T[]> {
	const response = await fetchFn(path);
	if (response.status === 401) redirect(303, '/login');
	if (!response.ok) error(503, 'データの取得に失敗');
	const body = (await response.json()) as { data_list?: T[] | null };
	return body.data_list ?? [];
}
