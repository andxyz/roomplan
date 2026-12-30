<script lang="ts">
	import { repeatText, roomCount, type SolvedHotel } from '#lib/rooms.ts';

	let { hotel }: { hotel: SolvedHotel } = $props();

	const again = $derived(new Set(hotel.repeats.flatMap((repeat) => repeat.students)));
</script>

<section class="flex min-w-0 flex-col gap-3" aria-label={hotel.name} data-hotel>
	<div>
		<h2 class="font-display text-2xl font-semibold wrap-anywhere">{hotel.name}</h2>
		<p class="text-muted">{roomCount(hotel)}</p>
	</div>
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
					<div
						data-student
						class={[
							'flex h-11 items-center gap-2 rounded-md border-2 bg-room pr-2 pl-1.5 font-semibold',
							again.has(name) ? 'border-warn' : 'border-transparent'
						]}
					>
						<span aria-hidden="true" class="h-7 w-2.5 flex-none rounded-[3px] bg-white"></span>
						<span class="truncate">{name}</span>
					</div>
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
