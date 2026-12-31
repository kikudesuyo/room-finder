<script lang="ts">
	import { goto, invalidateAll } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { ApiError, apiRequest } from '$lib/api';
	import ErrorMessage from '$lib/components/ErrorMessage.svelte';
	import OfferCard from '$lib/components/OfferCard.svelte';
	import { formatDate } from '$lib/format';
	import { FILTERS, SORTS, matchesFilter, sortOffers, type Filter, type Sort } from '$lib/offers';
	import type { Mark, Offer } from '$lib/types';

	let { data } = $props();

	let filter = $state<Filter>('active');
	let sort = $state<Sort>('new');
	let savingId = $state<number | null>(null);
	let markError = $state('');

	const shown = $derived(
		sortOffers(
			data.offers.filter((offer) => matchesFilter(offer, filter)),
			sort
		)
	);

	const select = (id: string) =>
		goto(resolve(`/?search=${encodeURIComponent(id)}`), { keepFocus: true });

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
</script>

<svelte:head><title>募集一覧 | Room Finder</title></svelte:head>

{#if data.searches.length === 0}
	<p class="py-10 text-center text-sm text-zinc-500">検索条件の登録なし</p>
{:else}
	<section class="flex flex-col gap-2" aria-label="検索条件">
		{#if data.searches.length > 1}
			<label class="flex flex-col gap-1.5 text-sm font-bold text-zinc-600">
				検索条件
				<select
					class="w-full rounded-xl bg-white px-3 py-3 text-base text-zinc-900 ring-1 ring-zinc-200"
					value={data.selected ? String(data.selected.id) : ''}
					onchange={(event) => select(event.currentTarget.value)}
				>
					<option value="" disabled>条件の選択</option>
					{#each data.searches as search (search.id)}
						<option value={String(search.id)}>
							#{search.id}（掲載中{search.active_count}件） {search.prompt.slice(0, 40)}
						</option>
					{/each}
				</select>
			</label>
		{/if}
		{#if data.selected}
			<div class="rounded-2xl bg-white p-4 ring-1 ring-zinc-200">
				<p class="text-sm whitespace-pre-wrap">{data.selected.prompt}</p>
				<p class="mt-2 text-xs text-zinc-500">
					掲載中{data.selected.active_count}件 / 全{data.selected.total_count}件
					{#if data.selected.last_checked_at}
						・最終確認 {formatDate(data.selected.last_checked_at)}
					{/if}
				</p>
			</div>
		{/if}
	</section>
{/if}

{#if data.selected}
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
			</button>
		{/each}
	</div>
	<div class="flex items-center justify-between text-sm">
		<span class="text-zinc-500">{shown.length}件</span>
		<select
			aria-label="並び順"
			bind:value={sort}
			class="rounded-xl bg-white px-3 py-2 text-base ring-1 ring-zinc-200"
		>
			{#each SORTS as item (item.value)}
				<option value={item.value}>{item.label}</option>
			{/each}
		</select>
	</div>
	<ErrorMessage message={markError} />
	<div class="grid items-start gap-3 md:grid-cols-2">
		{#each shown as offer (offer.id)}
			<OfferCard {offer} saving={savingId !== null} onmark={(mark) => setMark(offer, mark)} />
		{:else}
			<p class="col-span-full py-10 text-center text-sm text-zinc-500">該当する募集なし</p>
		{/each}
	</div>
{/if}
