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

	type Props = {
		offer: Offer;
		rank?: number;
		strengths: string[];
		stale: boolean;
		saving: boolean;
		onmark: (mark: Mark) => void;
	};
	let { offer, rank, strengths, stale, saving, onmark }: Props = $props();

	const top = $derived(rank !== undefined && rank <= 3);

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
	class={[
		'min-w-0 rounded-2xl bg-white p-3 wrap-anywhere ring-1 sm:p-4',
		top ? 'ring-2 ring-zinc-900' : 'ring-zinc-200'
	]}
>
	<div class="flex gap-3">
		{#if rank !== undefined}
			<span
				class={[
					'flex size-7 shrink-0 items-center justify-center rounded-full text-sm font-bold',
					top ? 'bg-zinc-900 text-white' : 'bg-zinc-100 text-zinc-500'
				]}
				aria-label="おすすめ{rank}位"
			>
				{rank}
			</span>
		{/if}
		<div class="min-w-0 flex-1">
			<div class="flex flex-col gap-x-4 gap-y-1 sm:flex-row sm:items-start sm:justify-between">
				<div class="min-w-0">
					<h3 class="font-bold">{offer.name ?? '名称不明'}</h3>
					<p class="text-sm text-zinc-600">
						{nearest ? formatAccess(nearest) : '交通の記録なし'}
					</p>
				</div>
				<div class="shrink-0 sm:text-right">
					<p class="text-xl leading-tight font-bold tabular-nums">
						{total === null ? '家賃不明' : formatYen(total)}
						{#if total !== null && offer.management_fee_yen === null}
							<span class="text-xs font-normal text-zinc-500">管理費不明</span>
						{/if}
					</p>
					{#if facts.length > 0}
						<p class="text-sm text-zinc-700 tabular-nums">{facts.join(' / ')}</p>
					{/if}
				</div>
			</div>

			{#if strengths.length > 0 || stale || offer.status === 'ended'}
				<ul class="mt-2 flex flex-wrap gap-1">
					{#if offer.status === 'ended'}
						<li class="rounded-md bg-zinc-200 px-2 py-0.5 text-xs font-bold text-zinc-600">
							掲載終了
						</li>
					{/if}
					{#each strengths as label (label)}
						<li class="rounded-md bg-emerald-50 px-2 py-0.5 text-xs font-bold text-emerald-800">
							{label}
						</li>
					{/each}
					{#if stale}
						<li class="rounded-md bg-amber-50 px-2 py-0.5 text-xs text-amber-800">
							{formatDate(offer.last_checked_at)}確認
						</li>
					{/if}
				</ul>
			{/if}

			<div class="mt-3 flex flex-wrap items-center gap-2">
				{#if isHttpUrl(offer.source_url)}
					<!-- eslint-disable svelte/no-navigation-without-resolve -- 掲載元は外部サイト -->
					<a
						href={offer.source_url}
						target="_blank"
						rel="noopener noreferrer"
						class="rounded-lg bg-zinc-900 px-3 py-2 text-xs font-bold text-white"
					>
						{sourceName(offer.source)} ↗
					</a>
					<!-- eslint-enable svelte/no-navigation-without-resolve -->
				{:else}
					<span class="text-xs text-zinc-500">{sourceName(offer.source)}</span>
				{/if}
				{#each marks as item (item.value)}
					<button
						type="button"
						aria-pressed={offer.mark === item.value}
						disabled={saving}
						onclick={() => onmark(offer.mark === item.value ? 'none' : item.value)}
						class="rounded-lg px-3 py-2 text-xs font-bold text-zinc-600 ring-1 ring-zinc-200 disabled:opacity-50 aria-pressed:bg-zinc-900 aria-pressed:text-white"
					>
						{item.label}
					</button>
				{/each}
			</div>

			<details class="mt-2 text-sm">
				<summary class="cursor-pointer py-1 text-xs font-bold text-zinc-500">根拠と詳細</summary>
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
		</div>
	</div>
</article>
