export class ApiError extends Error {
	constructor(
		public status: number,
		public code: string
	) {
		super(code);
		this.name = 'ApiError';
	}
}

type Envelope<T> = { data?: T; data_list?: T[]; error?: { code?: string } | null };

type Fetch = typeof fetch;

/** API を呼ぶ。失敗したときは error.code を持つ ApiError を投げる */
export async function apiRequest<T>(
	path: string,
	{
		method = 'GET',
		body,
		fetch: f = fetch
	}: { method?: string; body?: unknown; fetch?: Fetch } = {}
): Promise<Envelope<T>> {
	const response = await f(path, {
		method,
		headers: body === undefined ? undefined : { 'content-type': 'application/json' },
		body: body === undefined ? undefined : JSON.stringify(body)
	});
	const envelope = (await response.json().catch(() => null)) as Envelope<T> | null;
	if (!response.ok) {
		throw new ApiError(response.status, envelope?.error?.code ?? 'internal_error');
	}
	return envelope ?? {};
}
