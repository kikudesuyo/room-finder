import { error } from '@sveltejs/kit';

/** /api/auth/me の結果。401 だけを未ログインとし、それ以外の失敗は 503 にする */
export async function loadAuthenticated(fetchFn: typeof fetch): Promise<boolean> {
	let response: Response;
	try {
		response = await fetchFn('/api/auth/me');
	} catch {
		error(503, 'サーバーに接続できません');
	}
	if (response.status === 401) return false;
	if (!response.ok) error(503, 'サーバーに接続できません');
	const body = (await response.json().catch(() => null)) as {
		data?: { authenticated?: boolean };
	} | null;
	return body?.data?.authenticated === true;
}
