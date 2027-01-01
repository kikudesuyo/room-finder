<script lang="ts">
	import type { Snippet } from 'svelte';
	import type { HTMLButtonAttributes } from 'svelte/elements';

	type Props = HTMLButtonAttributes & {
		variant?: 'primary' | 'secondary' | 'ghost';
		/** 指定するとリンクになる。resolve() 済みの値を渡す */
		href?: string;
		children: Snippet;
	};
	let { variant = 'secondary', href, children, type = 'button', ...rest }: Props = $props();

	const base =
		'inline-flex shrink-0 items-center justify-center rounded-xl px-4 py-2 text-sm font-bold transition-colors focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-zinc-900 disabled:opacity-40';
	const variants = {
		primary: 'bg-zinc-900 text-white hover:bg-zinc-700',
		secondary: 'bg-white text-zinc-700 ring-1 ring-zinc-200 hover:bg-zinc-100',
		ghost: 'text-zinc-500 hover:text-zinc-900'
	};
</script>

{#if href}
	<!-- eslint-disable-next-line svelte/no-navigation-without-resolve -- 呼び出し側で resolve する -->
	<a {href} class={[base, variants[variant]]}>{@render children()}</a>
{:else}
	<button {type} class={[base, variants[variant]]} {...rest}>{@render children()}</button>
{/if}
