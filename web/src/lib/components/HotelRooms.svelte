<script lang="ts">
	import { repeatText, roomCount, roomOf, type SolvedHotel } from '#lib/rooms.ts';

	type Props = {
		hotel: SolvedHotel;
		picked: string;
		stayed: boolean;
		canStay: boolean;
		onstay: (over: boolean) => void;
	};
	let { hotel, picked = $bindable(), stayed, canStay, onstay }: Props = $props();

	const mates = $derived(roomOf(hotel, picked));
	const again = $derived(new Set(hotel.repeats.flatMap((repeat) => repeat.students)));
</script>

<section class="flex min-w-0 flex-col gap-3" aria-label={hotel.name} data-hotel>
	<div>
		<h2 class="font-display text-2xl font-semibold wrap-anywhere">{hotel.name}</h2>
		<p class="text-muted">{roomCount(hotel)}</p>
	</div>
	{#if canStay}
		<label class="flex min-h-11 cursor-pointer items-center gap-2.5">
			<input
				type="checkbox"
				class="size-5 flex-none accent-primary"
				checked={stayed}
				onchange={(event) => onstay(event.currentTarget.checked)}
			/>
			We’ve stayed here, keep these rooms
		</label>
	{/if}
	{#if hotel.repeats.length}
		<ul class="list-disc pl-5 font-semibold text-warn">
			{#each hotel.repeats as repeat, i (i)}
				<li>{repeatText(repeat)}</li>
			{/each}
		</ul>
	{/if}
	<ol class="grid grid-cols-[repeat(auto-fill,minmax(min(150px,100%),1fr))] items-start gap-2">
		{#each hotel.rooms as { position, size, students } (position)}
			<li class="flex min-w-0 flex-col gap-1 rounded-xl bg-white p-2">
				<p class="px-1 text-sm text-muted">Room {position}</p>
				{#each students as name, i (i)}
					<button
						type="button"
						aria-pressed={name === picked}
						data-student
						class={[
							'flex h-11 w-full cursor-pointer items-center gap-2 rounded-md border-2 pr-2 pl-1.5 text-left font-semibold',
							name === picked ? 'bg-primary text-white' : 'bg-room',
							mates?.students === students ? 'border-primary' : again.has(name) ? 'border-warn' : 'border-transparent'
						]}
						onclick={() => (picked = name === picked ? '' : name)}
					>
						<span aria-hidden="true" class="h-7 w-2.5 flex-none rounded-[3px] bg-white"></span>
						<span class="truncate">{name}</span>
					</button>
				{/each}
				{#each { length: size - students.length }, i (i)}
					<div class="flex h-11 items-center rounded-md border border-dashed border-line px-2.5 text-muted">
						Empty bed
					</div>
				{/each}
			</li>
		{/each}
	</ol>
</section>
