<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { ApiError, apiRequest } from '$lib/api';
	import ListForm from '$lib/components/ListForm.svelte';
	import type { Search } from '$lib/types';

	// search がなければ追加、あれば編集
	let { search }: { search?: Search } = $props();

	let saving = $state(false);
	let saveError = $state('');

	const save = async (name: string, prompt: string) => {
		saving = true;
		saveError = '';
		try {
			await apiRequest(search ? `/api/searches/${search.id}/replace` : '/api/searches', {
				method: 'POST',
				body: { name, prompt }
			});
			await goto(resolve('/lists'), { invalidateAll: true });
		} catch (e) {
			if (e instanceof ApiError && e.status === 401) {
				await goto(resolve('/login'), { invalidateAll: true });
				return;
			}
			saveError = '保存の失敗、時間をおいて再試行';
		} finally {
			saving = false;
		}
	};
</script>

<ListForm
	name={search?.name}
	prompt={search?.prompt}
	{saving}
	error={saveError}
	onsave={save}
	oncancel={() => goto(resolve('/lists'))}
/>
