<script lang="ts">
	import {
		formatAccess,
		formatDate,
		formatFee,
		formatYen,
		isHttpUrl,
		sourceName
	} from '$lib/format';
	import { nearestAccess, totalRent } from '$lib/offers';
	import type { Mark, Offer } from '$lib/types';

	type Props = { offer: Offer; saving: boolean; onmark: (mark: Mark) => void };
	let { offer, saving, onmark }: Props = $props();

	const total = $derived(totalRent(offer));
	const nearest = $derived(nearestAccess(offer.access));
	const facts = $derived(
		[
			offer.room_layout,
			offer.area_square_meters !== null && `${offer.area_square_meters}㎡`,
			offer.built_year !== null && `${offer.built_year}年築`,
			offer.floor
		].filter(Boolean)
	);
	const details = $derived(
		[
			['住所', offer.address],
			['家賃', offer.rent_yen === null ? null : formatYen(offer.rent_yen)],
			['管理費', offer.management_fee_yen === null ? null : formatFee(offer.management_fee_yen)],
			['敷金', offer.deposit_yen === null ? null : formatFee(offer.deposit_yen)],
			['礼金', offer.key_money_yen === null ? null : formatFee(offer.key_money_yen)],
			['向き', offer.direction],
			['入居', offer.available_from],
			['交通', (offer.access ?? []).map(formatAccess).join('\n')],
			['設備', (offer.amenities ?? []).join('、')],
			['不動産会社', offer.real_estate_company]
		].filter((row): row is [string, string] => Boolean(row[1]))
	);

	const marks = [
		{ value: 'interested', label: '気になる' },
		{ value: 'rejected', label: '見送り' }
	] as const;
</script>

<article
	class="flex min-w-0 flex-col gap-3 rounded-2xl bg-white p-4 wrap-anywhere ring-1 ring-zinc-200"
>
	<div class="flex items-start justify-between gap-2">
		<h2 class="font-bold">{offer.name ?? '名称不明'}</h2>
		{#if offer.status === 'ended'}
			<span class="shrink-0 rounded-md bg-zinc-200 px-2 py-0.5 text-xs font-bold text-zinc-600">
				掲載終了
			</span>
		{/if}
	</div>
	<div>
		<p class="text-2xl font-bold">
			{total === null ? '家賃不明' : formatYen(total)}
			{#if total !== null}
				<span class="text-xs font-normal text-zinc-500">
					{offer.management_fee_yen === null ? '管理費不明' : '管理費込'}
				</span>
			{/if}
		</p>
		{#if facts.length > 0}
			<p class="mt-1 text-sm">{facts.join(' / ')}</p>
		{/if}
		{#if nearest}
			<p class="mt-1 text-sm text-zinc-600">{formatAccess(nearest)}</p>
		{/if}
	</div>
	<div class="flex items-center justify-between gap-2 text-xs text-zinc-500">
		<span>最終確認 {formatDate(offer.last_checked_at)}</span>
		{#if isHttpUrl(offer.source_url)}
			<!-- eslint-disable svelte/no-navigation-without-resolve -- 掲載元は外部サイト -->
			<a
				href={offer.source_url}
				target="_blank"
				rel="noopener noreferrer"
				class="py-1 text-sm font-bold text-zinc-900 underline underline-offset-4"
			>
				{sourceName(offer.source)} ↗
			</a>
			<!-- eslint-enable svelte/no-navigation-without-resolve -->
		{:else}
			<span>{sourceName(offer.source)}</span>
		{/if}
	</div>
	<div class="grid grid-cols-2 gap-2">
		{#each marks as item (item.value)}
			<button
				type="button"
				aria-pressed={offer.mark === item.value}
				disabled={saving}
				onclick={() => onmark(offer.mark === item.value ? 'none' : item.value)}
				class="rounded-xl py-3 text-sm font-bold text-zinc-700 ring-1 ring-zinc-200 disabled:opacity-50 aria-pressed:bg-zinc-900 aria-pressed:text-white"
			>
				{item.label}
			</button>
		{/each}
	</div>
	<details class="text-sm">
		<summary class="cursor-pointer py-1 font-bold text-zinc-600">根拠と詳細</summary>
		<ul class="mt-2 flex flex-col gap-2">
			{#each offer.checks ?? [] as check, i (i)}
				<li class="rounded-xl bg-zinc-50 p-3">
					<p class="font-bold">{check.matched ? '○' : '×'} {check.condition}</p>
					<p class="mt-1 text-zinc-600">{check.evidence}</p>
				</li>
			{:else}
				<li class="text-zinc-500">根拠の記録なし</li>
			{/each}
		</ul>
		<dl class="mt-3 grid grid-cols-[auto_1fr] gap-x-4 gap-y-1">
			{#each details as [label, value] (label)}
				<dt class="text-zinc-500">{label}</dt>
				<dd class="whitespace-pre-line">{value}</dd>
			{/each}
			<dt class="text-zinc-500">初回確認</dt>
			<dd>{formatDate(offer.first_seen_at)}</dd>
		</dl>
	</details>
</article>
