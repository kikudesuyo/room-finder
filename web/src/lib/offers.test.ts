import { describe, expect, it } from 'vitest';
import { formatAccess, formatDate, formatFee, formatYen, isHttpUrl } from '$lib/format';
import {
	groupByStation,
	matchesFilter,
	nearestAccess,
	scoreOffers,
	sortOffers,
	strengths,
	totalRent
} from '$lib/offers';
import type { Offer } from '$lib/types';

const offer = (values: Partial<Offer>) =>
	({
		status: 'active',
		mark: 'none',
		rent_yen: null,
		management_fee_yen: null,
		area_square_meters: null,
		first_seen_at: '2026-01-01T00:00:00Z',
		...values
	}) as Offer;

describe('offers', () => {
	it('掲載中は見送りと掲載終了を除く', () => {
		expect(matchesFilter(offer({}), 'active')).toBe(true);
		expect(matchesFilter(offer({ mark: 'rejected' }), 'active')).toBe(false);
		expect(matchesFilter(offer({ status: 'ended' }), 'active')).toBe(false);
		expect(matchesFilter(offer({ status: 'ended', mark: 'interested' }), 'interested')).toBe(true);
	});

	it('合計家賃は管理費を足し、家賃が不明なら null', () => {
		expect(totalRent(offer({ rent_yen: 80000, management_fee_yen: 5000 }))).toBe(85000);
		expect(totalRent(offer({ management_fee_yen: 5000 }))).toBeNull();
	});

	it('並び替えは不明な値を末尾に置く', () => {
		const list = [
			offer({ id: 1, first_seen_at: '2026-01-01T00:00:00Z' }),
			offer({ id: 2, rent_yen: 90000, area_square_meters: 20 }),
			offer({
				id: 3,
				rent_yen: 70000,
				area_square_meters: 30,
				first_seen_at: '2026-02-01T00:00:00Z'
			})
		];
		expect(sortOffers(list, 'rent').map((o) => o.id)).toEqual([3, 2, 1]);
		expect(sortOffers(list, 'area').map((o) => o.id)).toEqual([3, 2, 1]);
		expect(sortOffers(list, 'new')[0].id).toBe(3);
	});

	it('徒歩がいちばん短い駅を選ぶ', () => {
		const access = [
			{ line: null, station: 'A', walk_minutes: null },
			{ line: null, station: 'B', walk_minutes: 9 },
			{ line: null, station: 'C', walk_minutes: 4 }
		];
		expect(nearestAccess(access)?.station).toBe('C');
		expect(nearestAccess(null)).toBeUndefined();
	});
});

describe('format', () => {
	it('金額、日付、駅の表示', () => {
		expect(formatYen(85500)).toBe('8.55万円');
		expect(formatYen(5000)).toBe('5,000円');
		expect(formatFee(0)).toBe('なし');
		expect(formatFee(null)).toBe('—');
		expect(formatDate('2026-03-31T16:00:00Z')).toBe('2026/4/1');
		expect(formatAccess({ line: '架空線', station: '見本', walk_minutes: 0 })).toBe(
			'架空線 見本駅 徒歩0分'
		);
	});

	it('http と https だけをリンクにする', () => {
		expect(isHttpUrl('https://example.com/a')).toBe(true);
		expect(isHttpUrl('javascript:alert(1)')).toBe(false);
		expect(isHttpUrl('/relative')).toBe(false);
	});
});

describe('おすすめ', () => {
	const now = Date.parse('2026-03-01T00:00:00Z');
	const fresh = '2026-02-28T00:00:00Z';
	const base = { floor: null, access: null, built_year: 2015, last_checked_at: fresh };
	const cheap = offer({ ...base, id: 1, rent_yen: 80000, area_square_meters: 30 });
	const pricey = offer({ ...base, id: 2, rent_yen: 110000, area_square_meters: 25 });

	it('安くて広いものが上で、確認が古いと下がる', () => {
		const scores = scoreOffers([cheap, pricey], now);
		expect(scores.get(1)).toBeGreaterThan(scores.get(2)!);
		const stale = scoreOffers([{ ...cheap, last_checked_at: '2026-01-01T00:00:00Z' }, pricey], now);
		expect(stale.get(1)).toBeLessThan(scores.get(1)!);
	});

	it('差がある項目だけを長所にする', () => {
		expect(strengths(cheap, [cheap, pricey])).toEqual(['最安', '最も広い', '10万円以下']);
		expect(strengths(pricey, [cheap, pricey])).toEqual([]);
	});

	it('駅名をそろえてまとめる', () => {
		const at = (station: string) => offer({ access: [{ line: null, station, walk_minutes: 4 }] });
		expect(
			groupByStation([at('蔵前'), at('浅草'), at('蔵前駅（都営浅草線）')]).map((g) => g.station)
		).toEqual(['蔵前', '浅草']);
	});
});
