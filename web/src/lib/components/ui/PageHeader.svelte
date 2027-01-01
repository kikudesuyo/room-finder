<script lang="ts">
	import type { Snippet } from 'svelte';

	type Props = {
		title: string;
		/** 戻り先。resolve() 済みの値を渡す */
		back?: { href: string; label: string };
		action?: Snippet;
	};
	let { title, back, action }: Props = $props();
</script>

<div class="flex flex-col gap-1">
	{#if back}
		<!-- eslint-disable svelte/no-navigation-without-resolve -- 呼び出し側で resolve する -->
		<a href={back.href} class="self-start text-xs font-bold text-zinc-500 hover:text-zinc-900">
			← {back.label}
		</a>
		<!-- eslint-enable svelte/no-navigation-without-resolve -->
	{/if}
	<div class="flex min-h-10 items-center justify-between gap-3">
		<h1 class="text-xl font-bold tracking-tight">{title}</h1>
		{@render action?.()}
	</div>
</div>
