<script lang="ts">
	import { tick } from 'svelte';
	import { resolve } from '$app/paths';
	import FileHelp from '#lib/components/FileHelp.svelte';
	import HotelCard from '#lib/components/HotelCard.svelte';
	import ImportButton from '#lib/components/ImportButton.svelte';
	import StayedCard from '#lib/components/StayedCard.svelte';
	import StepNote from '#lib/components/StepNote.svelte';
	import StepProblems from '#lib/components/StepProblems.svelte';
	import { trip } from '#lib/trip.svelte.ts';

	let cards: HTMLElement;

	async function add() {
		trip.addHotel();
		await tick();
		cards.querySelector<HTMLInputElement>('article:last-child input')?.focus();
	}

	const example = 'hotel,room_size,room_count\nFirst hotel,2,10\nFirst hotel,1,1\nSecond hotel,3,7';
</script>

<svelte:head><title>Hotels · Roomplan</title></svelte:head>

<div class="flex flex-wrap items-end justify-between gap-3">
	<div class="flex flex-col gap-2">
		<h1 class="title">Hotels</h1>
		<p class="text-muted">List them in the order you’ll stay there.</p>
	</div>
	<ImportButton accept=".csv" label="Hotel file" onfile={(file: File) => trip.importHotels(file)} />
</div>

<StepNote step="hotels" />

<div
	class="grid grid-cols-[repeat(auto-fit,minmax(min(350px,100%),1fr))] items-start gap-4 empty:hidden"
	bind:this={cards}
>
	{#each trip.plan.hotels as hotel, i (hotel)}
		{#if hotel.stayed}<StayedCard {i} />{:else}<HotelCard {i} />{/if}
	{/each}
</div>

<button type="button" class="outline-button h-13 w-full border-dashed bg-transparent" onclick={add}>Add a hotel</button>

<FileHelp
	title="What the hotel file should look like"
	text="A CSV with one row for each room size in a hotel."
	{example}
/>

<StepProblems step="hotels" />

<a href={resolve('/rooms')} class="primary-button w-full max-w-89.5">Put students in rooms</a>
