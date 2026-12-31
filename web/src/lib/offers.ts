import { stationName } from '$lib/format';
import type { Access, Offer } from '$lib/types';

export const FILTERS = [
	{ value: 'active', label: '掲載中' },
	{ value: 'interested', label: '気になる' },
	{ value: 'rejected', label: '見送り' },
	{ value: 'ended', label: '掲載終了' }
] as const;
export type Filter = (typeof FILTERS)[number]['value'];

export const SORTS = [
	{ value: 'recommended', label: 'おすすめ順' },
	{ value: 'station', label: '駅別' },
	{ value: 'rent', label: '安い順' },
	{ value: 'area', label: '広い順' },
	{ value: 'new', label: '新着順' }
] as const;
export type Sort = (typeof SORTS)[number]['value'];

/** 掲載中は見送りを除く */
export const matchesFilter = (offer: Offer, filter: Filter) => {
	switch (filter) {
		case 'active':
			return offer.status === 'active' && offer.mark !== 'rejected';
		case 'interested':
			return offer.mark === 'interested';
		case 'rejected':
			return offer.mark === 'rejected';
		case 'ended':
			return offer.status === 'ended';
	}
};

/** 家賃と管理費の合計。家賃が不明なら null */
export const totalRent = (offer: Offer) =>
	offer.rent_yen === null ? null : offer.rent_yen + (offer.management_fee_yen ?? 0);

/** 不明な値は末尾に置く */
const compare = (a: number | null, b: number | null, direction: 1 | -1) => {
	if (a === null || b === null) return Number(a === null) - Number(b === null);
	return (a - b) * direction;
};

export const sortOffers = (offers: Offer[], sort: Sort, scores = new Map<number, number>()) =>
	[...offers].sort((a, b) => {
		if (sort === 'recommended' || sort === 'station')
			return (scores.get(b.id) ?? 0) - (scores.get(a.id) ?? 0);
		if (sort === 'rent') return compare(totalRent(a), totalRent(b), 1);
		if (sort === 'area') return compare(a.area_square_meters, b.area_square_meters, -1);
		return Date.parse(b.first_seen_at) - Date.parse(a.first_seen_at);
	});

/** 徒歩がいちばん短い駅 */
export const nearestAccess = (access: Access[] | null) =>
	[...(access ?? [])].sort((a, b) => compare(a.walk_minutes, b.walk_minutes, 1))[0];

/** 最終確認からこの日数を超えたら、空室を確認し直す対象 */
export const STALE_DAYS = 14;

export const isStale = (offer: Offer, now: number) =>
	now - Date.parse(offer.last_checked_at) > STALE_DAYS * 86_400_000;

/** いちばん近い駅の名前。表記の「駅」はそろえる */
export const stationOf = (offer: Offer) =>
	stationName(nearestAccess(offer.access)?.station ?? '') || '駅不明';

const walkOf = (offer: Offer) => nearestAccess(offer.access)?.walk_minutes ?? null;

type Pick = (offer: Offer) => number | null;

const known = (offers: Offer[], pick: Pick) =>
	offers.map(pick).filter((value): value is number => value !== null);

// 比較対象の中で 0 (不利) から 1 (有利)。不明は不利、差がなければ中間
const rate = (offers: Offer[], pick: Pick, lowerIsBetter: boolean) => {
	const values = known(offers, pick);
	const min = Math.min(...values);
	const max = Math.max(...values);
	return (offer: Offer) => {
		const value = pick(offer);
		if (value === null) return 0;
		if (max === min) return 0.5;
		const ratio = (value - min) / (max - min);
		return lowerIsBetter ? 1 - ratio : ratio;
	};
};

/** おすすめの点数 (0 から 100)。同じ検索条件の中での比較 */
export const scoreOffers = (offers: Offer[], now: number) => {
	const rent = rate(offers, totalRent, true);
	const area = rate(offers, (o) => o.area_square_meters, false);
	const built = rate(offers, (o) => o.built_year, false);
	const walk = rate(offers, walkOf, true);
	return new Map(
		offers.map((o) => {
			const score = 40 * rent(o) + 25 * area(o) + 20 * built(o) + 15 * walk(o);
			// 確認が古いものは、もう無いかもしれないので下げる
			return [o.id, isStale(o, now) ? score * 0.7 : score];
		})
	);
};

/** 比較対象の中で目立つ長所 */
export const strengths = (offer: Offer, offers: Offer[]) => {
	const best = (pick: Pick, choose: (...values: number[]) => number) => {
		const value = pick(offer);
		const values = known(offers, pick);
		return value !== null && new Set(values).size > 1 && value === choose(...values);
	};
	const walk = walkOf(offer);
	return [
		best(totalRent, Math.min) && '最安',
		best((o) => o.area_square_meters, Math.max) && '最も広い',
		best((o) => o.built_year, Math.max) && '最も築浅',
		walk !== null && walk <= 3 && `駅${walk}分`,
		offer.floor !== null && /^([3-9]|\d{2,})階/.test(offer.floor) && '3階以上',
		(totalRent(offer) ?? Infinity) <= 100_000 && '10万円以下'
	].filter((label): label is string => Boolean(label));
};

/** 並びを保ったまま駅でまとめる。件数の多い駅から */
export const groupByStation = (offers: Offer[]) => {
	const groups = new Map<string, Offer[]>();
	for (const offer of offers) {
		const station = stationOf(offer);
		groups.set(station, [...(groups.get(station) ?? []), offer]);
	}
	return [...groups]
		.map(([station, list]) => ({ station, offers: list }))
		.sort((a, b) => b.offers.length - a.offers.length);
};
