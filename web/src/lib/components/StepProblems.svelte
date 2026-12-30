<script lang="ts">
	import type { Step } from '#lib/problems.ts';
	import { trip } from '#lib/trip.svelte.ts';

	let { step }: { step: Step } = $props();

	const problems = $derived(trip.problems.filter((p) => p.step === step && !p.waiting));
</script>

{#if problems.length}
	<ul class="flex list-disc flex-col gap-1 pl-5 font-semibold text-warn">
		{#each problems as { text }, i (i)}
			<li class="wrap-anywhere">{text}</li>
		{/each}
	</ul>
{/if}
