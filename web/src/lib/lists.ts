import type { Search } from '$lib/types';

/** 名前がないリストは条件の冒頭を出す */
export const listName = (search: Search) =>
	search.name ||
	(search.prompt
		.split(/[、,\n]+/)
		.find(Boolean)
		?.slice(0, 16) ??
		'');
