<script lang="ts">
	import ErrorMessage from '$lib/components/ErrorMessage.svelte';

	type Props = {
		name?: string;
		prompt?: string;
		saving: boolean;
		error: string;
		onsave: (name: string, prompt: string) => void;
		oncancel?: () => void;
	};
	let { name = '', prompt = '', saving, error, onsave, oncancel }: Props = $props();

	// 開いた時点の値から編集を始める
	// svelte-ignore state_referenced_locally
	let draftName = $state(name);
	// svelte-ignore state_referenced_locally
	let draftPrompt = $state(prompt);
	const unchanged = $derived(draftName.trim() === name && draftPrompt.trim() === prompt);

	const field = 'w-full rounded-xl bg-white px-3 py-2 text-base ring-1 ring-zinc-300';
</script>

<form
	class="flex flex-col gap-3 rounded-2xl bg-white p-4 ring-1 ring-zinc-200"
	onsubmit={(event) => {
		event.preventDefault();
		onsave(draftName, draftPrompt);
	}}
>
	<label class="flex flex-col gap-1 text-xs font-bold text-zinc-500">
		名前
		<input
			bind:value={draftName}
			maxlength="40"
			required
			placeholder="例 駅近で安め"
			class={field}
		/>
	</label>
	<label class="flex flex-col gap-1 text-xs font-bold text-zinc-500">
		条件
		<textarea
			bind:value={draftPrompt}
			rows="4"
			maxlength="4000"
			required
			placeholder="路線、駅徒歩、広さ、家賃、設備など"
			class={field}></textarea>
	</label>
	{#if draftPrompt.trim() !== prompt}
		<p class="text-xs text-zinc-500">この条件の候補は次の検索後に表示</p>
	{/if}
	<ErrorMessage message={error} />
	<div class="flex justify-end gap-2">
		{#if oncancel}
			<button
				type="button"
				onclick={oncancel}
				class="rounded-xl px-4 py-2 text-sm font-bold text-zinc-600 ring-1 ring-zinc-200"
			>
				やめる
			</button>
		{/if}
		<button
			type="submit"
			disabled={saving || unchanged || !draftName.trim() || !draftPrompt.trim()}
			class="rounded-xl bg-zinc-900 px-4 py-2 text-sm font-bold text-white disabled:opacity-40"
		>
			保存
		</button>
	</div>
</form>
