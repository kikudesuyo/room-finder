<script lang="ts">
	let { children } = $props();
</script>

<!-- 設定は読み書きしやすい幅にそろえる -->
<div class="mx-auto flex w-full max-w-2xl flex-col gap-4">{@render children()}</div>
