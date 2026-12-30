<script lang="ts">
	import { tick } from 'svelte';
	import { bedsIn, bedStatus } from '#lib/plan.ts';
	import { trip } from '#lib/trip.svelte.ts';
	import Beds from './Beds.svelte';
	import Icon from './Icon.svelte';
	import Stepper from './Stepper.svelte';

	let { i }: { i: number } = $props();

	const hotel = $derived(trip.plan.hotels[i]);
	const name = $derived(trip.hotelName(i));
	const students = $derived(trip.plan.students.length);

	async function move(event: MouseEvent & { currentTarget: HTMLButtonElement }, to: number) {
		const button = event.currentTarget;
		trip.moveHotel(i, to);
		await tick();
		if (button.disabled) button.closest('article')?.querySelector('input')?.focus();
		else button.focus(); // a card that moves in the page loses the focus
	}
</script>

<article class="flex min-w-0 flex-col gap-3.5 rounded-xl bg-white p-4" aria-label="Hotel {i + 1}">
	<div class="flex items-center gap-0.5">
		<span aria-hidden="true" class="w-5.5 flex-none font-display text-xl font-bold text-primary">{i + 1}</span>
		<input
			class="field flex-1 font-semibold"
			aria-label="Name of hotel {i + 1}"
			placeholder="Hotel name"
			autocomplete="off"
			bind:value={hotel.name}
		/>
		<button
			type="button"
			class="icon-button"
			aria-label="Move {name} earlier"
			disabled={i === 0 || trip.plan.hotels[i - 1].stayed}
			onclick={(event) => move(event, i - 1)}
		>
			<Icon name="up" />
		</button>
		<button
			type="button"
			class="icon-button"
			aria-label="Move {name} later"
			disabled={i === trip.plan.hotels.length - 1}
			onclick={(event) => move(event, i + 1)}
		>
			<Icon name="down" />
		</button>
		<button type="button" class="icon-button" aria-label="Remove {name}" onclick={() => trip.removeHotel(i)}>
			<Icon name="close" />
		</button>
	</div>
	<Beds {hotel} {students} />
	<div class="flex flex-col gap-4">
		{#each hotel.rooms as room, j (room)}
			<div class="flex flex-col gap-2" role="group" aria-label="Room size {j + 1}">
				<div class="flex items-center gap-2.5">
					<Stepper bind:value={room.count} label="Number of rooms" less="Fewer rooms" more="More rooms" />
					<span class="whitespace-nowrap">{room.count === 1 ? 'room' : 'rooms'} with</span>
				</div>
				<div class="flex items-center gap-2.5">
					<Stepper
						bind:value={room.size}
						label="Number of beds in each room"
						less="Fewer beds in each room"
						more="More beds in each room"
					/>
					<span class="flex-1 whitespace-nowrap">
						{room.size === 1 ? 'bed' : 'beds'}{room.size !== 1 && room.count !== 1 ? ' each' : ''}
					</span>
					<button
						type="button"
						class="icon-button"
						aria-label="Remove this room size"
						onclick={() => hotel.rooms.splice(j, 1)}
					>
						<Icon name="close" />
					</button>
				</div>
			</div>
		{/each}
	</div>
	<div class="flex flex-wrap items-center justify-between gap-x-4 gap-y-2">
		<p class={['font-semibold', bedsIn(hotel) < students && 'text-warn']}>{bedStatus(hotel, students)}</p>
		<button type="button" class="outline-button" onclick={() => hotel.rooms.push({ size: 1, count: 1 })}>
			Add a room size
		</button>
	</div>
</article>
