<script lang="ts">
	import { roomOf, verdict } from '#lib/rooms.ts';
	import { trip } from '#lib/trip.svelte.ts';
	import HotelRooms from './HotelRooms.svelte';
	import PlanText from './PlanText.svelte';
	import Roommates from './Roommates.svelte';

	let picked = $state('');

	const hotels = $derived(trip.outcome?.hotels ?? []);
	const repeats = $derived(hotels.some((hotel) => hotel.repeats.length));

	const stays = $derived(trip.plan.hotels.filter((hotel) => hotel.stayed).length);

	$effect(() => {
		if (!trip.outcome && !trip.busy && !trip.failure) void trip.solve('show');
	});
</script>

<div class="flex flex-wrap items-end justify-between gap-x-8 gap-y-4">
	<div class="flex flex-[1_1_320px] flex-col gap-2">
		<h1 class="title">{trip.plan.name}</h1>
		{#if trip.outcome}
			<p aria-live="polite" class={['font-semibold', repeats && 'text-warn']}>{verdict(hotels)}</p>
			<p class="text-muted">Tap a name to see everyone they room with.</p>
		{:else if !trip.failure}
			<p class="text-muted">Roomplan fills the rooms.</p>
		{/if}
	</div>
	{#if trip.outcome}
		<div class="flex flex-wrap gap-2">
			{#if !trip.outcome.saved}
				<button type="button" class="primary-button" aria-disabled={trip.busy} onclick={() => trip.solve('save')}>
					Save these rooms
				</button>
			{/if}
			{#if stays < hotels.length}<button
					type="button"
					class="outline-button h-12"
					aria-disabled={trip.busy}
					onclick={() => trip.solve('reshuffle')}
				>
					{stays ? 'Reshuffle later hotels' : 'Reshuffle'}
				</button>{/if}
		</div>
	{/if}
</div>
<div aria-live="polite" class="empty:hidden">
	{#if trip.outcome?.saved}
		<p class="max-w-155">
			Rooms saved. Later trips will avoid these roommates.
			{#if stays < hotels.length}
				After each stay, check it off below: its rooms then stay put if you change the plan.
			{/if}
			{#if !trip.downloaded}Download the plan file to keep this trip.{/if}
		</p>
	{/if}
</div>
{#if trip.failure}
	<div role="alert" class="flex flex-col items-start gap-3">
		<p class="font-semibold wrap-anywhere whitespace-pre-line text-warn">{trip.failure.text}</p>
		<button type="button" class="outline-button" onclick={() => trip.failure && trip.solve(trip.failure.action)}>
			Try again
		</button>
	</div>
{/if}
{#if trip.outcome}
	<div class="grid grid-cols-[repeat(auto-fit,minmax(min(340px,100%),1fr))] items-start gap-x-6 gap-y-8">
		{#each hotels as hotel, i (hotel.name)}
			<HotelRooms
				{hotel}
				bind:picked
				stayed={i < stays}
				canStay={trip.outcome.saved || stays > 0}
				onstay={(over: boolean) => trip.setStayed(i, over)}
			/>
		{/each}
	</div>
	{#if hotels.some((hotel) => roomOf(hotel, picked))}
		<Roommates {hotels} bind:picked />
	{/if}
	<PlanText />
{/if}
