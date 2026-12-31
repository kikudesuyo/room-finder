import { describe, expect, it, vi } from 'vitest';
import { loadAuthenticated } from '$lib/server/auth';

const load = (fn: () => Promise<Response>) =>
	loadAuthenticated(vi.fn(fn) as unknown as typeof fetch);

describe('loadAuthenticated', () => {
	it('200 で authenticated なら true', async () => {
		expect(await load(async () => Response.json({ data: { authenticated: true } }))).toBe(true);
	});
	it('401 だけを未ログインにする', async () => {
		expect(await load(async () => new Response('{}', { status: 401 }))).toBe(false);
	});
	it.each([500, 502, 503])('%i は 503 を投げる', async (status) => {
		await expect(load(async () => new Response('{}', { status }))).rejects.toMatchObject({
			status: 503
		});
	});
	it('ネットワークエラーは 503 を投げる', async () => {
		await expect(
			load(async () => {
				throw new TypeError('fetch failed');
			})
		).rejects.toMatchObject({ status: 503 });
	});
});
