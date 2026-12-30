<script lang="ts">
	import { bedsIn, type Hotel } from '#lib/plan.ts';

	let { hotel, students }: { hotel: Hotel; students: number } = $props();

	const missing = $derived(Math.max(0, students - bedsIn(hotel)));
</script>

<div aria-hidden="true" class="flex flex-wrap gap-1.5">
	{#each hotel.rooms as { size, count }, i (i)}
		{#each { length: size ? Math.min(count, 99) : 0 }, room (room)}
			<div class="flex flex-wrap gap-1 rounded-md bg-room p-1.5">
				{#each { length: Math.min(size, 99) }, bed (bed)}
					<div class="h-5.5 w-3.5 rounded-[3px] bg-primary p-0.5">
						<div class="h-1.25 rounded-[1.5px] bg-white"></div>
					</div>
				{/each}
			</div>
		{/each}
	{/each}
	{#each { length: missing }, bed (bed)}
		<div class="p-1.5"><div class="h-5.5 w-3.5 rounded-[3px] border-[1.5px] border-dashed border-warn"></div></div>
	{/each}
</div>
