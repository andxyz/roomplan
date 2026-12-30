<script lang="ts">
	import { resolve } from '$app/paths';
	import { months } from '#lib/months.ts';
	import { trip } from '#lib/trip.svelte.ts';

	const [year = '', month = ''] = $derived(trip.plan.month.split('-'));
</script>

<svelte:head><title>Trip · Roomplan</title></svelte:head>

<h1 class="title">Trip</h1>
<div class="flex max-w-120 flex-col gap-4">
	<label class="field-label">Name<input class="field" bind:value={trip.plan.name} autocomplete="off" /></label>
	<div class="flex gap-3">
		<label class="field-label flex-2">
			Month
			<select class="field" bind:value={() => month, (value) => (trip.plan.month = `${year}-${value}`)}>
				{#each months as name, i (name)}
					<option value={String(i + 1).padStart(2, '0')}>{name}</option>
				{/each}
			</select>
		</label>
		<label class="field-label flex-1">
			Year
			<input
				class="field"
				inputmode="numeric"
				maxlength="4"
				bind:value={() => year, (value) => (trip.plan.month = `${value.replace(/\D/g, '')}-${month}`)}
			/>
		</label>
	</div>
</div>
<a href={resolve('/students')} class="primary-button w-full max-w-89.5">Next: Students</a>
