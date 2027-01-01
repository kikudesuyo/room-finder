<script lang="ts">
	import type { Snippet } from 'svelte';

	let { children }: { children: Snippet } = $props();
</script>

<div class="rounded-2xl bg-white p-4 ring-1 ring-zinc-200 sm:p-5">{@render children()}</div>
