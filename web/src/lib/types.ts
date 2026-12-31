export type Search = {
	name: string;
	id: number;
	prompt: string;
	created_at: string;
	active_count: number;
	total_count: number;
	last_checked_at: string | null;
};

export type Access = { line: string | null; station: string | null; walk_minutes: number | null };

export type Check = { condition: string; matched: boolean; evidence: string };

export type Mark = 'none' | 'interested' | 'rejected';

export type Offer = {
	id: number;
	search_id: number;
	source: string;
	source_url: string;
	name: string | null;
	address: string | null;
	room_layout: string | null;
	floor: string | null;
	direction: string | null;
	real_estate_company: string | null;
	available_from: string | null;
	exterior_image_url: string | null;
	floor_plan_image_url: string | null;
	rent_yen: number | null;
	management_fee_yen: number | null;
	deposit_yen: number | null;
	key_money_yen: number | null;
	built_year: number | null;
	area_square_meters: number | null;
	access: Access[] | null;
	amenities: string[] | null;
	checks: Check[] | null;
	status: 'active' | 'ended';
	mark: Mark;
	first_seen_at: string;
	last_checked_at: string;
};
