<script lang="ts">
	import type { Step } from '#lib/problems.ts';
	import { trip } from '#lib/trip.svelte.ts';

	let { step }: { step: Step | 'file' } = $props();

	const note = $derived(trip.note?.place === step ? trip.note : null);
</script>

<div aria-live="polite" class={['flex flex-wrap items-center gap-x-3 gap-y-1', !note && 'sr-only']}>
	{#if note}
		<p class={note.bad ? 'font-semibold wrap-anywhere whitespace-pre-line text-warn' : 'text-muted'}>{note.text}</p>
		{#if note.before}
			<button type="button" class="outline-button" onclick={() => trip.undo()}>Undo</button>
		{/if}
	{/if}
</div>
