<script lang="ts">
	import { goto, invalidateAll } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { ApiError, apiRequest } from '$lib/api';
	import ErrorMessage from '$lib/components/ErrorMessage.svelte';
	import OfferCard from '$lib/components/OfferCard.svelte';
	import { formatDate, formatYen } from '$lib/format';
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
	const groups = $derived(
		sort === 'station' ? groupByStation(shown) : [{ station: '', offers: shown }]
	);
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
		<ul class="flex flex-wrap gap-1.5">
			{#each conditions(data.selected.prompt) as condition, i (i)}
				<li class="rounded-md bg-zinc-200/60 px-2 py-0.5 text-xs text-zinc-700">{condition}</li>
			{/each}
		</ul>
		{#if staleCount > 0}
			<p class="rounded-lg bg-amber-50 px-3 py-2 text-xs text-amber-800">
				{staleCount}件は確認から2週間以上、空室の再確認待ち
				{#if data.selected.last_checked_at}
					（最後の確認 {formatDate(data.selected.last_checked_at)}）
				{/if}
			</p>
		{/if}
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

	{#if stations.length > 1}
		<div class="flex gap-2 overflow-x-auto p-0.5" role="group" aria-label="エリア">
			<button
				type="button"
				aria-pressed={!activeStation}
				onclick={() => (station = '')}
				class={chip}
			>
				全エリア
			</button>
			{#each stations as group (group.station)}
				<button
					type="button"
					aria-pressed={activeStation === group.station}
					onclick={() => (station = group.station)}
					class={chip}
				>
					{group.station}
					{group.offers.length}
				</button>
			{/each}
		</div>
	{/if}

	<div class="flex items-center justify-between gap-3">
		<p class="text-xs text-zinc-500">
			{sort === 'recommended' ? '家賃・広さ・築年・駅徒歩の比較順' : `${shown.length}件`}
		</p>
		<select
			aria-label="並び順"
			bind:value={sort}
			class="rounded-xl bg-white px-3 py-2 text-sm ring-1 ring-zinc-200"
		>
			{#each SORTS as item (item.value)}
				<option value={item.value}>{item.label}</option>
			{/each}
		</select>
	</div>
	<ErrorMessage message={markError} />

	{#each groups as group (group.station)}
		{#if group.station}
			<h2 class="mt-2 flex items-baseline gap-2 font-bold">
				{group.station}
				<span class="text-xs font-normal text-zinc-500">
					{group.offers.length}件 {cheapest(group.offers)}
				</span>
			</h2>
		{/if}
		<ul class="flex flex-col gap-2">
			{#each group.offers as offer (offer.id)}
				<li>
					<OfferCard
						{offer}
						rank={filter === 'active' ? ranks.get(offer.id) : undefined}
						strengths={strengths(offer, pool)}
						stale={offer.status === 'active' && isStale(offer, data.now)}
						saving={savingId !== null}
						onmark={(mark) => setMark(offer, mark)}
					/>
				</li>
			{:else}
				<li class="py-10 text-center text-sm text-zinc-500">該当する募集なし</li>
			{/each}
		</ul>
	{/each}
{/if}
