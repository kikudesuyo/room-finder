<script lang="ts">
	import { goto, invalidateAll } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { ApiError, apiRequest } from '$lib/api';
	import ErrorMessage from '$lib/components/ErrorMessage.svelte';
	import OfferCard from '$lib/components/OfferCard.svelte';
	import { formatYen } from '$lib/format';
	import {
		FILTERS,
		SORTS,
		groupByStation,
		isStale,
		matchesFilter,
		scoreOffers,
		sortOffers,
		stationOf,
		strengths,
		totalRent,
		type Filter,
		type Sort
	} from '$lib/offers';
	import type { Mark, Offer } from '$lib/types';

	let { data } = $props();

	let filter = $state<Filter>('active');
	let sort = $state<Sort>('recommended');
	let station = $state('');
	let savingId = $state<number | null>(null);
	let markError = $state('');

	// 順位と長所は、掲載中で見送っていない募集の中で決める
	const pool = $derived(data.offers.filter((offer) => matchesFilter(offer, 'active')));
	const scores = $derived(scoreOffers(pool, data.now));
	const ranks = $derived(
		new Map(sortOffers(pool, 'recommended', scores).map((offer, i) => [offer.id, i + 1]))
	);

	const filtered = $derived(data.offers.filter((offer) => matchesFilter(offer, filter)));
	const stations = $derived(groupByStation(filtered));
	// 絞り込みを変えて駅がなくなったら、すべてに戻す
	const activeStation = $derived(stations.some((g) => g.station === station) ? station : '');
	const shown = $derived(
		sortOffers(
			filtered.filter((offer) => !activeStation || stationOf(offer) === activeStation),
			sort,
			scores
		)
	);
	const sections = $derived.by(() => {
		if (sort === 'station') {
			return groupByStation(shown).map((group) => ({
				key: group.station,
				title: group.station,
				note: `${group.offers.length}件 ${cheapest(group.offers)}`,
				featured: false,
				offers: group.offers
			}));
		}
		if (sort === 'recommended' && filter === 'active' && shown.length > 3) {
			return [
				{ key: 'top', title: 'まず見る3件', note: '', featured: true, offers: shown.slice(0, 3) },
				{
					key: 'rest',
					title: 'ほかの候補',
					note: `${shown.length - 3}件`,
					featured: false,
					offers: shown.slice(3)
				}
			];
		}
		return [{ key: 'all', title: '', note: '', featured: false, offers: shown }];
	});
	const staleCount = $derived(pool.filter((offer) => isStale(offer, data.now)).length);

	const cheapest = (offers: Offer[]) => {
		const rents = offers.map(totalRent).filter((rent): rent is number => rent !== null);
		return rents.length ? `${formatYen(Math.min(...rents))}から` : '';
	};

	const conditions = (prompt: string) => prompt.split(/[、,\n]+/).filter(Boolean);

	const select = (id: number) => {
		station = '';
		return goto(resolve(`/?search=${id}`), { keepFocus: true });
	};

	const setMark = async (offer: Offer, mark: Mark) => {
		savingId = offer.id;
		markError = '';
		try {
			await apiRequest(`/api/offers/${offer.id}/mark`, { method: 'PUT', body: { mark } });
			await invalidateAll();
		} catch (e) {
			if (e instanceof ApiError && e.status === 401) {
				await goto(resolve('/login'), { invalidateAll: true });
				return;
			}
			markError = '保存の失敗、時間をおいて再試行';
		} finally {
			savingId = null;
		}
	};

	const chip =
		'shrink-0 rounded-full bg-white px-3.5 py-1.5 text-sm font-bold text-zinc-600 ring-1 ring-zinc-200 aria-pressed:bg-zinc-900 aria-pressed:text-white aria-pressed:ring-zinc-900';
</script>

<svelte:head><title>募集一覧 | Room Finder</title></svelte:head>

{#if !data.selected}
	<p class="py-10 text-center text-sm text-zinc-500">検索条件の登録なし</p>
{:else}
	<section class="flex flex-col gap-2" aria-label="検索条件">
		{#if data.searches.length > 1}
			<div class="flex gap-2 overflow-x-auto p-0.5">
				{#each data.searches as search (search.id)}
					<button
						type="button"
						aria-pressed={search.id === data.selected.id}
						onclick={() => select(search.id)}
						class={chip}
					>
						{conditions(search.prompt)[0]?.slice(0, 16)}
						{search.active_count}
					</button>
				{/each}
			</div>
		{/if}
		<details class="text-xs text-zinc-500">
			<summary class="cursor-pointer truncate py-1">{data.selected.prompt}</summary>
			<p class="py-1 text-zinc-700">{data.selected.prompt}</p>
			{#if staleCount > 0}
				<p class="py-1">{staleCount}件は空室の再確認待ち</p>
			{/if}
		</details>
	</section>

	<div
		class="grid grid-cols-4 gap-1 rounded-xl bg-zinc-200/60 p-1"
		role="group"
		aria-label="絞り込み"
	>
		{#each FILTERS as item (item.value)}
			<button
				type="button"
				aria-pressed={filter === item.value}
				onclick={() => (filter = item.value)}
				class="rounded-lg py-2 text-xs font-bold text-zinc-600 aria-pressed:bg-white aria-pressed:text-zinc-900 aria-pressed:shadow-sm"
			>
				{item.label}
				{data.offers.filter((offer) => matchesFilter(offer, item.value)).length}
			</button>
		{/each}
	</div>

	<div class="grid grid-cols-2 gap-2">
		<select
			aria-label="エリア"
			value={activeStation}
			onchange={(event) => (station = event.currentTarget.value)}
			class="rounded-xl bg-white px-3 py-2.5 text-sm ring-1 ring-zinc-200"
		>
			<option value="">全エリア</option>
			{#each stations as group (group.station)}
				<option value={group.station}>{group.station}（{group.offers.length}）</option>
			{/each}
		</select>
		<select
			aria-label="並び順"
			bind:value={sort}
			class="rounded-xl bg-white px-3 py-2.5 text-sm ring-1 ring-zinc-200"
		>
			{#each SORTS as item (item.value)}
				<option value={item.value}>{item.label}</option>
			{/each}
		</select>
	</div>
	<ErrorMessage message={markError} />

	{#each sections as section (section.key)}
		{#if section.title}
			<h2 class="mt-2 flex items-baseline gap-2 text-sm font-bold">
				{section.title}
				<span class="text-xs font-normal text-zinc-500">{section.note}</span>
			</h2>
		{/if}
		<ul class="grid gap-3 md:grid-cols-3">
			{#each section.offers as offer (offer.id)}
				<li
					class={[
						'rounded-2xl bg-white',
						section.featured ? 'ring-2 ring-zinc-900' : 'ring-1 ring-zinc-200'
					]}
				>
					<OfferCard
						{offer}
						rank={filter === 'active' ? ranks.get(offer.id) : undefined}
						strengths={strengths(offer, pool)}
						stale={offer.status === 'active' && isStale(offer, data.now)}
						featured={section.featured}
						saving={savingId !== null}
						onmark={(mark) => setMark(offer, mark)}
					/>
				</li>
			{:else}
				<li class="col-span-full py-10 text-center text-sm text-zinc-500">該当する募集なし</li>
			{/each}
		</ul>
	{/each}
{/if}
