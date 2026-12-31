import type { Access } from '$lib/types';

/** 家賃などの金額。1 万円以上は万円で表す */
export const formatYen = (value: number) =>
	value >= 10_000
		? `${(value / 10_000).toLocaleString('ja-JP', { maximumFractionDigits: 4 })}万円`
		: `${value.toLocaleString('ja-JP')}円`;

/** 敷金と礼金。0 は「なし」、不明は「—」 */
export const formatFee = (value: number | null) =>
	value === null ? '—' : value === 0 ? 'なし' : formatYen(value);

// サーバーと端末で表示が変わらないように、時間帯を固定する
const dateFormat = new Intl.DateTimeFormat('ja-JP', {
	timeZone: 'Asia/Tokyo',
	year: 'numeric',
	month: 'numeric',
	day: 'numeric'
});

export const formatDate = (value: string) => {
	const date = new Date(value);
	return Number.isNaN(date.getTime()) ? '—' : dateFormat.format(date);
};

/** 駅名の表記をそろえる。「蔵前駅（都営浅草線）」は「蔵前」 */
export const stationName = (station: string) =>
	station
		.replace(/[（(][^（）()]*[）)]/g, '')
		.trim()
		.replace(/駅$/, '');

export const formatAccess = ({ line, station, walk_minutes }: Access) =>
	[line, station && `${stationName(station)}駅`, walk_minutes !== null && `徒歩${walk_minutes}分`]
		.filter((part) => typeof part === 'string' && part !== '')
		.join(' ');

const SOURCE_NAMES: Record<string, string> = {
	homes: "LIFULL HOME'S",
	yahoo: 'Yahoo!不動産'
};

export const sourceName = (source: string) => SOURCE_NAMES[source] ?? source;

export const isHttpUrl = (input: string) => {
	try {
		const { protocol } = new URL(input);
		return protocol === 'http:' || protocol === 'https:';
	} catch {
		return false;
	}
};
