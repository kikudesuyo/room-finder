const DROP_REQUEST_HEADERS = [
	'host',
	'connection',
	'content-length',
	'x-forwarded-proto',
	'x-forwarded-host',
	'keep-alive',
	'te',
	'trailer',
	'upgrade',
	'proxy-authorization',
	'proxy-connection'
];
const DROP_RESPONSE_HEADERS = [
	'content-encoding',
	'content-length',
	'transfer-encoding',
	'connection',
	'keep-alive',
	'te',
	'trailer',
	'upgrade',
	'proxy-authorization',
	'proxy-connection',
	'x-forwarded-host'
];
const STATE_CHANGING_METHODS = ['POST', 'PUT', 'PATCH', 'DELETE'];
const NO_BODY_STATUSES = [101, 204, 205, 304];

export const UPSTREAM_TIMEOUT_MS = 10_000;
export const MAX_BODY_BYTES = 16 * 1024;
// MCP は募集をまとめて記録するので、本文の上限と待ち時間を広げる
export const MCP_TIMEOUT_MS = 60_000;
export const MCP_MAX_BODY_BYTES = 512 * 1024;

/** API と同じエンベロープ形式のエラー応答 */
export function errorResponse(status: number, code: string): Response {
	return new Response(JSON.stringify({ meta: {}, error: { code }, data_type: 'error' }), {
		status,
		headers: { 'content-type': 'application/json' }
	});
}

/** /api/* を API の origin へ中継する。Cookie と Set-Cookie はそのまま通す */
export async function proxyToApi(
	request: Request,
	url: URL,
	apiOrigin: string,
	forwardFetch: typeof fetch = fetch
): Promise<Response> {
	const mcp = url.pathname === '/api/mcp' || url.pathname.startsWith('/api/mcp/');
	const maxBodyBytes = mcp ? MCP_MAX_BODY_BYTES : MAX_BODY_BYTES;
	const timeoutMs = mcp ? MCP_TIMEOUT_MS : UPSTREAM_TIMEOUT_MS;
	const stateChanging = STATE_CHANGING_METHODS.includes(request.method);

	if (stateChanging) {
		const origin = request.headers.get('origin');
		if (origin !== null && origin !== url.origin) return errorResponse(403, 'forbidden');
		const length = Number(request.headers.get('content-length') ?? 0);
		if (length > maxBodyBytes) return errorResponse(413, 'invalid_input');
	}

	// 相対 URL として解釈させず、origin を固定してパスだけを差し込む ("//x" で別 origin に向かわせない)
	const target = new URL(apiOrigin);
	target.pathname = url.pathname;
	target.search = url.search;
	if (
		target.origin !== new URL(apiOrigin).origin ||
		(target.pathname !== '/api' && !target.pathname.startsWith('/api/'))
	) {
		return errorResponse(400, 'invalid_input');
	}

	const headers = new Headers(request.headers);
	for (const name of DROP_REQUEST_HEADERS) headers.delete(name);
	headers.set('x-forwarded-proto', url.protocol.replace(':', ''));

	const hasBody = request.method !== 'GET' && request.method !== 'HEAD';
	let upstream: Response;
	try {
		upstream = await forwardFetch(target, {
			method: request.method,
			headers,
			body: hasBody ? request.body : undefined,
			redirect: 'manual',
			signal: AbortSignal.timeout(timeoutMs),
			duplex: 'half'
		} as RequestInit);
	} catch (e) {
		// URL とヘッダーは出さず、例外名だけ残す
		console.error('proxy upstream error:', e instanceof Error ? e.name : 'unknown');
		return errorResponse(502, 'upstream_error');
	}

	const responseHeaders = new Headers(upstream.headers);
	for (const name of DROP_RESPONSE_HEADERS) responseHeaders.delete(name);
	const noBody = request.method === 'HEAD' || NO_BODY_STATUSES.includes(upstream.status);
	return new Response(noBody ? null : upstream.body, {
		status: upstream.status,
		statusText: upstream.statusText,
		headers: responseHeaders
	});
}
