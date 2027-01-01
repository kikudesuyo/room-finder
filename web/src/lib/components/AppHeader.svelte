<script lang="ts">
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import Button from '$lib/components/ui/Button.svelte';

	let { authenticated, onlogout }: { authenticated: boolean; onlogout: () => void } = $props();

	const onLists = $derived(page.url.pathname.startsWith('/lists'));
	const tab =
		'flex h-14 items-center border-b-2 border-transparent px-3 text-sm font-bold text-zinc-500 hover:text-zinc-900 aria-[current=page]:border-zinc-900 aria-[current=page]:text-zinc-900';
</script>

<header class="sticky top-0 z-10 border-b border-zinc-200/70 bg-white">
	<div class="mx-auto flex h-14 max-w-5xl items-center gap-2 px-4">
		<a href={resolve('/')} class="mr-auto text-lg font-bold tracking-tight whitespace-nowrap">
			Room Finder
		</a>
		{#if authenticated}
			<nav class="flex">
				<a href={resolve('/')} aria-current={onLists ? undefined : 'page'} class={tab}>候補</a>
				<a href={resolve('/lists')} aria-current={onLists ? 'page' : undefined} class={tab}>
					条件設定
				</a>
			</nav>
			<Button variant="ghost" onclick={onlogout}>
				<span class="text-xs">ログアウト</span>
			</Button>
		{/if}
	</div>
</header>
