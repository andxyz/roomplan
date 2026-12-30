<script lang="ts">
	import ProblemList from '#lib/components/ProblemList.svelte';
	import { trip } from '#lib/trip.svelte.ts';
</script>

<svelte:head><title>Rooms · Roomplan</title></svelte:head>

{#if trip.problems.length}
	<ProblemList problems={trip.problems} />
{:else}
	<h1 class="title">{trip.plan.name}</h1>
{/if}
