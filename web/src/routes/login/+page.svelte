<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { apiRequest } from '$lib/api';
	import ErrorMessage from '$lib/components/ErrorMessage.svelte';
	import { loginErrorMessage } from '$lib/messages';

	let password = $state('');
	let error = $state('');
	let busy = $state(false);

	const submit = async (event: SubmitEvent) => {
		event.preventDefault();
		error = '';
		if (password === '') {
			error = 'パスワードの入力が必要';
			return;
		}
		busy = true;
		try {
			await apiRequest('/api/auth/login', { method: 'POST', body: { password } });
			await goto(resolve('/'), { invalidateAll: true });
		} catch (e) {
			error = loginErrorMessage(e);
		} finally {
			busy = false;
		}
	};
</script>

<svelte:head><title>ログイン | Room Finder</title></svelte:head>

<div class="mx-auto flex w-full max-w-sm flex-col gap-6 py-10">
	<h1 class="text-2xl font-bold">ログイン</h1>
	<form class="flex flex-col gap-4" method="post" onsubmit={submit} novalidate>
		<label class="flex flex-col gap-1.5 text-sm font-bold text-zinc-600">
			パスワード
			<input
				type="password"
				autocomplete="current-password"
				bind:value={password}
				class="w-full rounded-xl bg-white px-3 py-3 text-base text-zinc-900 ring-1 ring-zinc-200 outline-none focus:ring-2 focus:ring-zinc-900"
			/>
		</label>
		<ErrorMessage message={error} />
		<button
			type="submit"
			disabled={busy}
			class="rounded-xl bg-zinc-900 px-4 py-3 text-sm font-bold text-white hover:bg-zinc-700 disabled:opacity-50"
		>
			ログイン
		</button>
	</form>
</div>
