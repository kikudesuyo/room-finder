<script lang="ts">
	let { message }: { message: string } = $props();
</script>

{#if message}
	<p role="alert" class="rounded-md border border-red-300 bg-red-50 p-3 text-center text-red-700">
		{message}
	</p>
{/if}
