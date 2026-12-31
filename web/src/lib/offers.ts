import type { Access, Offer } from '$lib/types';

export const FILTERS = [
	{ value: 'active', label: '掲載中' },
	{ value: 'interested', label: '気になる' },
	{ value: 'rejected', label: '見送り' },
	{ value: 'ended', label: '掲載終了' }
] as const;
export type Filter = (typeof FILTERS)[number]['value'];

export const SORTS = [
	{ value: 'new', label: '新着順' },
	{ value: 'rent', label: '家賃の安い順' },
	{ value: 'area', label: '広い順' }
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

export const sortOffers = (offers: Offer[], sort: Sort) =>
	[...offers].sort((a, b) => {
		if (sort === 'rent') return compare(totalRent(a), totalRent(b), 1);
		if (sort === 'area') return compare(a.area_square_meters, b.area_square_meters, -1);
		return Date.parse(b.first_seen_at) - Date.parse(a.first_seen_at);
	});

/** 徒歩がいちばん短い駅 */
export const nearestAccess = (access: Access[] | null) =>
	[...(access ?? [])].sort((a, b) => compare(a.walk_minutes, b.walk_minutes, 1))[0];
