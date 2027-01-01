<script lang="ts">
	import { resolve } from '$app/paths';
	import Button from '$lib/components/ui/Button.svelte';
	import Card from '$lib/components/ui/Card.svelte';
	import PageHeader from '$lib/components/ui/PageHeader.svelte';
	import { listName } from '$lib/lists';

	let { data } = $props();
</script>

<svelte:head><title>条件設定 | Room Finder</title></svelte:head>

<PageHeader title="条件設定">
	{#snippet action()}
		<Button variant="primary" href={resolve('/lists/new')}>＋ リストを追加</Button>
	{/snippet}
</PageHeader>

<ul class="flex flex-col gap-3">
	{#each data.searches as search (search.id)}
		<li>
			<Card>
				<div class="flex items-start justify-between gap-3">
					<div class="min-w-0 wrap-anywhere">
						<h2 class="font-bold">{listName(search)}</h2>
						<p class="mt-0.5 text-xs text-zinc-500">掲載中 {search.active_count}件</p>
					</div>
					<Button href={resolve(`/lists/${search.id}`)}>編集</Button>
				</div>
				<p class="mt-3 border-t border-zinc-100 pt-3 text-sm whitespace-pre-wrap text-zinc-700">
					{search.prompt}
				</p>
			</Card>
		</li>
	{:else}
		<li class="py-10 text-center text-sm text-zinc-500">リストの登録なし</li>
	{/each}
</ul>
