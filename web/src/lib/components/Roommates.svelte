<script lang="ts">
	import { roommates, type SolvedHotel } from '#lib/rooms.ts';
	import Icon from './Icon.svelte';

	let { hotels, picked = $bindable() }: { hotels: SolvedHotel[]; picked: string } = $props();
</script>

<section
	aria-label="Roommates of {picked}"
	class="sticky bottom-3 max-h-[50dvh] overflow-y-auto rounded-xl bg-primary pt-3 pr-2 pb-4 pl-4 text-white shadow-lg"
>
	<div class="flex items-center justify-between gap-2">
		<h2 class="font-display text-xl font-semibold wrap-anywhere">{picked}</h2>
		<button type="button" class="icon-button text-white outline-white" aria-label="Close" onclick={() => (picked = '')}>
			<Icon name="close" />
		</button>
	</div>
	<dl class="flex flex-wrap gap-x-8 gap-y-1.5" aria-live="polite">
		{#each hotels as hotel (hotel.name)}
			<div class="flex flex-[1_1_280px] gap-3">
				<dt class="w-29 flex-none wrap-anywhere">{hotel.name}</dt>
				<dd class="min-w-0 font-semibold">{roommates(hotel, picked)}</dd>
			</div>
		{/each}
	</dl>
</section>
