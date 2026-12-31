<script lang="ts">
	import './layout.css';
	import { goto, invalidateAll } from '$app/navigation';
	import { resolve } from '$app/paths';
	import ErrorMessage from '$lib/components/ErrorMessage.svelte';
	import { apiRequest } from '$lib/api';

	let { data, children } = $props();

	let logoutError = $state('');

	const logout = async () => {
		logoutError = '';
		try {
			await apiRequest('/api/auth/logout', { method: 'POST' });
			await goto(resolve('/login'), { invalidateAll: true });
		} catch {
			logoutError = 'ログアウトの失敗';
			await invalidateAll();
		}
	};
</script>

<svelte:head>
	<title>Room Finder</title>
</svelte:head>

<header class="sticky top-0 z-10 border-b border-zinc-200/70 bg-white">
	<div class="mx-auto flex h-14 max-w-5xl items-center justify-between px-4">
		<a href={resolve('/')} class="text-lg font-bold tracking-tight">Room Finder</a>
		{#if data.authenticated}
			<button
				type="button"
				onclick={logout}
				class="rounded-xl px-3 py-2 text-xs font-bold text-zinc-600 ring-1 ring-zinc-200 hover:bg-zinc-100"
			>
				ログアウト
			</button>
		{/if}
	</div>
</header>

<main class="mx-auto flex w-full max-w-5xl flex-col gap-4 px-4 py-5">
	<ErrorMessage message={logoutError} />
	{@render children()}
</main>
