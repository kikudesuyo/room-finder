<script lang="ts">
	import { resolve } from '$app/paths';
	import ListEditor from '$lib/components/ListEditor.svelte';
	import PageHeader from '$lib/components/ui/PageHeader.svelte';
</script>

<svelte:head><title>リストを追加 | Room Finder</title></svelte:head>

<PageHeader title="リストを追加" back={{ href: resolve('/lists'), label: '条件設定' }} />
<ListEditor />
