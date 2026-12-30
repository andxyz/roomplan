<script lang="ts">
	import ProblemList from '#lib/components/ProblemList.svelte';
	import Rooms from '#lib/components/Rooms.svelte';
	import { trip } from '#lib/trip.svelte.ts';
</script>

<svelte:head><title>Rooms · Roomplan</title></svelte:head>

{#if trip.problems.length}
	<ProblemList problems={trip.problems} />
{:else}
	<Rooms />
{/if}
