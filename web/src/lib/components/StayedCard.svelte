<script lang="ts">
	import { plural } from '#lib/plan.ts';
	import { trip } from '#lib/trip.svelte.ts';
	import Beds from './Beds.svelte';

	let { i }: { i: number } = $props();

	const hotel = $derived(trip.plan.hotels[i]);
</script>

<article class="flex min-w-0 flex-col items-start gap-3.5 rounded-xl bg-white p-4" aria-label="Hotel {i + 1}">
	<div class="flex min-h-11 items-center gap-0.5">
		<span aria-hidden="true" class="w-5.5 flex-none font-display text-xl font-bold text-primary">{i + 1}</span>
		<h2 class="font-semibold wrap-anywhere">{hotel.name}</h2>
	</div>
	<Beds {hotel} students={0} />
	<ul>
		{#each hotel.rooms as { size, count }, j (j)}
			<li>{plural(count, 'room')} with {plural(size, 'bed')}{size !== 1 && count !== 1 ? ' each' : ''}</li>
		{/each}
	</ul>
	<p class="font-semibold">You’ve stayed here, so its rooms stay the same.</p>
	<button type="button" class="outline-button" onclick={() => trip.reopenHotel(i)}>Change this hotel</button>
</article>
