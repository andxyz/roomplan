<script lang="ts">
	import type { Step } from '#lib/problems.ts';
	import { trip } from '#lib/trip.svelte.ts';

	let { step }: { step: Step } = $props();

	const note = $derived(trip.note?.step === step ? trip.note : null);
</script>

<div aria-live="polite" class={['flex flex-wrap items-center gap-x-3 gap-y-1', !note && 'sr-only']}>
	{#if note}
		<p class={note.bad ? 'font-semibold text-warn' : 'text-muted'}>{note.text}</p>
		{#if note.before}
			<button type="button" class="outline-button" onclick={() => trip.undo()}>Undo</button>
		{/if}
	{/if}
</div>
