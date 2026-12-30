<script lang="ts">
	import { tick } from 'svelte';
	import { resolve } from '$app/paths';
	import HotelCard from '#lib/components/HotelCard.svelte';
	import StepNote from '#lib/components/StepNote.svelte';
	import { trip } from '#lib/trip.svelte.ts';

	let cards: HTMLElement;

	async function add() {
		trip.addHotel();
		await tick();
		cards.querySelector<HTMLInputElement>('article:last-child input')?.focus();
	}
</script>

<svelte:head><title>Hotels · Roomplan</title></svelte:head>

<div class="flex flex-col gap-2">
	<h1 class="title">Hotels</h1>
	<p class="text-muted">List them in the order you’ll stay there.</p>
</div>

<StepNote step="hotels" />

<div
	class="grid grid-cols-[repeat(auto-fit,minmax(min(350px,100%),1fr))] items-start gap-4 empty:hidden"
	bind:this={cards}
>
	{#each trip.plan.hotels as hotel, i (hotel)}
		<HotelCard {i} />
	{/each}
</div>

<button type="button" class="outline-button h-13 w-full border-dashed bg-transparent" onclick={add}>Add a hotel</button>

<a href={resolve('/rooms')} class="primary-button w-full max-w-89.5">Put students in rooms</a>
