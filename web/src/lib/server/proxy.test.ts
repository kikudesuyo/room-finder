import { describe, expect, it, vi } from 'vitest';
import { MAX_BODY_BYTES, MCP_MAX_BODY_BYTES, proxyToApi } from '$lib/server/proxy';

describe('proxyToApi', () => {
	it('メソッド、本文、Cookie、X-Forwarded-Proto を通し、Set-Cookie を返す', async () => {
		const upstream = new Headers({
			'content-type': 'application/json',
			'content-encoding': 'gzip'
		});
		upstream.append('set-cookie', 'room_finder_session=abc; Path=/; HttpOnly');
		upstream.append('set-cookie', 'other=1; Path=/');
		const forward = vi.fn(
			async () => new Response('{"ok":true}', { status: 201, headers: upstream })
		);

		const url = new URL('https://room-finder.kikudesuyo.dev/api/auth/login?x=1');
		const request = new Request(url, {
			method: 'POST',
			headers: {
				cookie: 'room_finder_session=old',
				host: 'room-finder.kikudesuyo.dev',
				'x-forwarded-proto': 'http'
			},
			body: '{"a":1}'
		});
		const response = await proxyToApi(
			request,
			url,
			'https://api.example.test',
			forward as unknown as typeof fetch
		);

		const [target, init] = forward.mock.calls[0] as unknown as [URL, RequestInit];
		expect(String(target)).toBe('https://api.example.test/api/auth/login?x=1');
		expect(init.method).toBe('POST');
		const headers = init.headers as Headers;
		expect(headers.get('cookie')).toBe('room_finder_session=old');
		expect(headers.get('x-forwarded-proto')).toBe('https');
		expect(headers.has('host')).toBe(false);
		expect(response.status).toBe(201);
		expect(response.headers.getSetCookie()).toHaveLength(2);
		expect(response.headers.has('content-encoding')).toBe(false);
		expect(await response.text()).toBe('{"ok":true}');
	});

	it('GET では本文を送らない', async () => {
		const forward = vi.fn(async () => new Response('{}'));
		const url = new URL('http://localhost:5174/api/searches');
		await proxyToApi(
			new Request(url),
			url,
			'http://localhost:8082',
			forward as unknown as typeof fetch
		);
		const [, init] = forward.mock.calls[0] as unknown as [URL, RequestInit];
		expect(init.body).toBeUndefined();
		expect((init.headers as Headers).get('x-forwarded-proto')).toBe('http');
	});

	const run = (
		request: Request,
		forward: ReturnType<typeof vi.fn>,
		api = 'https://api.example.test'
	) => proxyToApi(request, new URL(request.url), api, forward as unknown as typeof fetch);

	it.each([
		'https://web.test/api',
		'https://web.test/api/..',
		'https://web.test/api//x',
		'https://web.test/api//evil.test/x',
		'https://web.test//evil.test/api',
		'https://web.test/api/%2e%2e/x',
		'https://web.test/api/%2E%2E/%2e%2e/x'
	])('%s は別 origin にも /api 外にも向かわない', async (raw) => {
		vi.spyOn(console, 'error').mockImplementation(() => {});
		const forward = vi.fn(async () => new Response('{}'));
		const response = await run(new Request(raw), forward);
		if (forward.mock.calls.length === 0) {
			expect(response.status).toBe(400);
			return;
		}
		const [target] = forward.mock.calls[0] as unknown as [URL];
		expect(target.origin).toBe('https://api.example.test');
		expect(target.pathname === '/api' || target.pathname.startsWith('/api/')).toBe(true);
	});

	it('上流が例外のとき 502 とエンベロープを返し、例外名だけログに出す', async () => {
		const spy = vi.spyOn(console, 'error').mockImplementation(() => {});
		const forward = vi.fn(async () => {
			throw new TypeError('connect failed https://secret.test');
		});
		const response = await run(new Request('https://web.test/api/searches'), forward);
		expect(response.status).toBe(502);
		expect(await response.json()).toEqual({
			meta: {},
			error: { code: 'upstream_error' },
			data_type: 'error'
		});
		expect(spy).toHaveBeenCalledWith('proxy upstream error:', 'TypeError');
		expect(JSON.stringify(spy.mock.calls)).not.toContain('secret.test');
	});

	it('上流 fetch に 10 秒のタイムアウトの signal を付け、タイムアウトは 502 になる', async () => {
		vi.spyOn(console, 'error').mockImplementation(() => {});
		const forward = vi.fn(async (_u: URL, init: RequestInit) => {
			expect(init.signal).toBeInstanceOf(AbortSignal);
			throw new DOMException('timed out', 'TimeoutError');
		});
		const response = await run(new Request('https://web.test/api/searches'), forward);
		expect(response.status).toBe(502);
	});

	it('timeout が 10 秒の signal を使う', async () => {
		const spy = vi.spyOn(AbortSignal, 'timeout');
		const forward = vi.fn(async () => new Response('{}'));
		await run(new Request('https://web.test/api/searches'), forward);
		expect(spy).toHaveBeenCalledWith(10_000);
		spy.mockRestore();
	});

	it('content-length が 16KB を超える状態変更は上流へ流さず 413', async () => {
		const forward = vi.fn(async () => new Response('{}'));
		const request = new Request('https://web.test/api/searches', {
			method: 'POST',
			headers: { 'content-length': String(MAX_BODY_BYTES + 1) },
			body: 'x'
		});
		const response = await run(request, forward);
		expect(response.status).toBe(413);
		expect((await response.json()).error.code).toBe('invalid_input');
		expect(forward).not.toHaveBeenCalled();
	});

	it('ちょうど 16KB は通す', async () => {
		const forward = vi.fn(async () => new Response('{}'));
		const request = new Request('https://web.test/api/searches', {
			method: 'POST',
			headers: { 'content-length': String(MAX_BODY_BYTES) },
			body: 'x'
		});
		await run(request, forward);
		expect(forward).toHaveBeenCalledOnce();
	});

	it.each(['POST', 'PUT', 'PATCH', 'DELETE'])(
		'%s で Origin が一致しなければ 403、一致か無しなら通す',
		async (method) => {
			const forward = vi.fn(async () => new Response('{}'));
			const make = (headers: Record<string, string>) =>
				new Request('https://web.test/api/searches', { method, headers, body: '{}' });

			const denied = await run(make({ origin: 'https://evil.test' }), forward);
			expect(denied.status).toBe(403);
			expect((await denied.json()).error.code).toBe('forbidden');
			expect(forward).not.toHaveBeenCalled();

			await run(make({ origin: 'https://web.test' }), forward);
			await run(make({}), forward);
			expect(forward).toHaveBeenCalledTimes(2);
		}
	);

	it('GET は Origin が違っても止めない', async () => {
		const forward = vi.fn(async () => new Response('{}'));
		await run(
			new Request('https://web.test/api/searches', { headers: { origin: 'https://evil.test' } }),
			forward
		);
		expect(forward).toHaveBeenCalledOnce();
	});

	it('hop-by-hop ヘッダーと x-forwarded-host を、リクエストとレスポンスの両方で除く', async () => {
		const names = [
			'keep-alive',
			'te',
			'trailer',
			'upgrade',
			'proxy-authorization',
			'proxy-connection'
		];
		const upstreamHeaders = new Headers({ 'x-forwarded-host': 'a', 'x-keep': '1' });
		for (const n of ['keep-alive', 'proxy-authenticate-x']) upstreamHeaders.set(n, '1');
		const forward = vi.fn(async () => new Response('{}', { headers: upstreamHeaders }));
		const requestHeaders = new Headers({ 'x-forwarded-host': 'evil.test', 'x-keep': '1' });
		for (const n of names) requestHeaders.set(n, n === 'te' ? 'trailers' : '1');
		const response = await run(
			new Request('https://web.test/api/searches', { headers: requestHeaders }),
			forward
		);
		const [, init] = forward.mock.calls[0] as unknown as [URL, RequestInit];
		const sent = init.headers as Headers;
		for (const n of [...names, 'x-forwarded-host']) expect(sent.has(n)).toBe(false);
		expect(sent.get('x-keep')).toBe('1');
		expect(response.headers.has('keep-alive')).toBe(false);
		expect(response.headers.has('x-forwarded-host')).toBe(false);
		expect(response.headers.get('x-keep')).toBe('1');
	});

	it('HEAD と 204 は本文を返さない', async () => {
		const head = await run(
			new Request('https://web.test/api/searches', { method: 'HEAD' }),
			vi.fn(async () => new Response('abc', { status: 200 }))
		);
		expect(head.status).toBe(200);
		expect(head.body).toBeNull();

		const noContent = await run(
			new Request('https://web.test/api/searches/1', { method: 'DELETE' }),
			vi.fn(async () => new Response(null, { status: 204 }))
		);
		expect(noContent.status).toBe(204);
		expect(noContent.body).toBeNull();
	});

	const mcp = (headers: Record<string, string>) =>
		new Request('https://web.test/api/mcp', { method: 'POST', headers, body: '{}' });

	it('/api/mcp は Origin なしで Authorization と Accept を通し、60 秒待つ', async () => {
		const spy = vi.spyOn(AbortSignal, 'timeout');
		const forward = vi.fn(async () => new Response('{}'));
		await run(
			mcp({ authorization: 'Bearer test', accept: 'application/json, text/event-stream' }),
			forward
		);
		const [, init] = forward.mock.calls[0] as unknown as [URL, RequestInit];
		const sent = init.headers as Headers;
		expect(sent.get('authorization')).toBe('Bearer test');
		expect(sent.get('accept')).toBe('application/json, text/event-stream');
		expect(spy).toHaveBeenCalledWith(60_000);
		spy.mockRestore();
	});

	it('/api/mcp の本文は 512KB まで', async () => {
		const forward = vi.fn(async () => new Response('{}'));
		await run(mcp({ 'content-length': String(MCP_MAX_BODY_BYTES) }), forward);
		expect(forward).toHaveBeenCalledOnce();
		const response = await run(mcp({ 'content-length': String(MCP_MAX_BODY_BYTES + 1) }), forward);
		expect(response.status).toBe(413);
		expect(forward).toHaveBeenCalledOnce();
	});
});
