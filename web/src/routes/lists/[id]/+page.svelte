<script lang="ts">
	import { resolve } from '$app/paths';
	import ListEditor from '$lib/components/ListEditor.svelte';
	import PageHeader from '$lib/components/ui/PageHeader.svelte';

	let { data } = $props();
</script>

<svelte:head><title>リストを編集 | Room Finder</title></svelte:head>

<PageHeader title="リストを編集" back={{ href: resolve('/lists'), label: '条件設定' }} />
{#key data.search.id}
	<ListEditor search={data.search} />
{/key}
