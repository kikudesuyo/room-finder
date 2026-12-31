<script lang="ts">
	import {
		formatAccess,
		formatDate,
		formatFee,
		formatYen,
		isHttpUrl,
		sourceName,
		stationName
	} from '$lib/format';
	import { nearestAccess, totalRent } from '$lib/offers';
	import type { Mark, Offer } from '$lib/types';

	type Props = {
		offer: Offer;
		rank?: number;
		strengths: string[];
		stale: boolean;
		featured: boolean;
		saving: boolean;
		onmark: (mark: Mark) => void;
	};
	let { offer, rank, strengths, stale, featured, saving, onmark }: Props = $props();

	const total = $derived(totalRent(offer));
	const nearest = $derived(nearestAccess(offer.access));
	const facts = $derived(
		[
			offer.room_layout,
			offer.area_square_meters !== null && `${offer.area_square_meters}㎡`,
			offer.built_year !== null && `${offer.built_year}年築`,
			offer.floor?.replace(/[（(].*$/, '').replace(/\/.*$/, '')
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

	const images = $derived(
		[
			{ label: '外観', url: offer.exterior_image_url },
			{ label: '間取り', url: offer.floor_plan_image_url }
		].filter((image): image is { label: string; url: string } =>
			Boolean(image.url && isHttpUrl(image.url))
		)
	);

	const marks = [
		{ value: 'interested', label: '気になる' },
		{ value: 'rejected', label: '見送り' }
	] as const;
</script>

<article class="flex h-full min-w-0 flex-col gap-1.5 p-4 wrap-anywhere">
	{#if images.length > 0}
		<div class={['mb-1 grid gap-2', images.length > 1 ? 'grid-cols-2' : 'grid-cols-1']}>
			{#each images as image (image.label)}
				<!-- eslint-disable svelte/no-navigation-without-resolve -- 掲載元の画像 -->
				<a href={image.url} target="_blank" rel="noopener noreferrer">
					<img
						src={image.url}
						alt="{offer.name ?? '名称不明'}の{image.label}"
						loading="lazy"
						referrerpolicy="no-referrer"
						class={[
							'aspect-[4/3] w-full rounded-xl bg-zinc-100',
							image.label === '間取り' ? 'object-contain' : 'object-cover'
						]}
					/>
				</a>
				<!-- eslint-enable svelte/no-navigation-without-resolve -->
			{/each}
		</div>
	{/if}
	<div class="flex items-baseline justify-between gap-2">
		<p class="text-2xl font-bold tabular-nums">
			{total === null ? '家賃不明' : formatYen(total)}
			{#if total !== null && offer.management_fee_yen === null}
				<span class="text-xs font-normal text-zinc-500">管理費不明</span>
			{/if}
		</p>
		{#if rank !== undefined}
			<span class="shrink-0 text-xs font-bold text-zinc-400">{rank}位</span>
		{/if}
	</div>

	<h3 class="leading-snug font-bold">
		{#if isHttpUrl(offer.source_url)}
			<!-- eslint-disable svelte/no-navigation-without-resolve -- 掲載元は外部サイト -->
			<a
				href={offer.source_url}
				target="_blank"
				rel="noopener noreferrer"
				class="underline decoration-zinc-300 underline-offset-4"
			>
				{offer.name ?? '名称不明'} ↗
			</a>
			<!-- eslint-enable svelte/no-navigation-without-resolve -->
		{:else}
			{offer.name ?? '名称不明'}
		{/if}
	</h3>

	<p class="text-sm text-zinc-700">
		{#if nearest}
			{stationName(nearest.station ?? '')}駅
			{#if nearest.walk_minutes !== null}徒歩{nearest.walk_minutes}分{/if}
		{:else}
			交通の記録なし
		{/if}
	</p>
	{#if facts.length > 0}
		<p class="text-sm text-zinc-500 tabular-nums">{facts.join(' · ')}</p>
	{/if}

	{#if strengths.length > 0 || offer.status === 'ended'}
		<p class="text-xs font-bold text-emerald-700">
			{#if offer.status === 'ended'}<span class="mr-2 text-zinc-500">掲載終了</span>{/if}
			{strengths.slice(0, featured ? 3 : 2).join(' · ')}
		</p>
	{/if}

	<div class="mt-auto flex items-end justify-between gap-2 pt-1">
		<details class="min-w-0 flex-1 text-sm">
			<summary class="cursor-pointer py-2 text-xs text-zinc-500">詳細</summary>
			<p class="text-xs text-zinc-500">
				{sourceName(offer.source)} · {formatDate(offer.last_checked_at)}確認{stale
					? ' (再確認待ち)'
					: ''}
			</p>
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
		<div class="flex shrink-0 gap-1.5 self-start">
			{#each marks as item (item.value)}
				<button
					type="button"
					aria-pressed={offer.mark === item.value}
					disabled={saving}
					onclick={() => onmark(offer.mark === item.value ? 'none' : item.value)}
					class="rounded-full px-3 py-1.5 text-xs font-bold text-zinc-600 ring-1 ring-zinc-200 disabled:opacity-50 aria-pressed:bg-zinc-900 aria-pressed:text-white"
				>
					{item.label}
				</button>
			{/each}
		</div>
	</div>
</article>
