<script lang="ts">
	import './layout.css';
	import { goto, invalidateAll } from '$app/navigation';
	import { resolve } from '$app/paths';
	import AppHeader from '$lib/components/AppHeader.svelte';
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

<AppHeader authenticated={data.authenticated} onlogout={logout} />

<main class="mx-auto flex w-full max-w-5xl flex-col gap-4 px-4 py-5">
	<ErrorMessage message={logoutError} />
	{@render children()}
</main>
