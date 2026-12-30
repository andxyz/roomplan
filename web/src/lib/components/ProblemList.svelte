<script lang="ts">
	import { resolve } from '$app/paths';
	import type { Problem } from '#lib/problems.ts';

	let { problems }: { problems: Problem[] } = $props();

	const routes = { trip: resolve('/'), students: resolve('/students'), hotels: resolve('/hotels') };
</script>

<div class="flex flex-col gap-2">
	<h1 class="title">Rooms</h1>
	<p class="text-muted">Fix {problems.length === 1 ? 'this' : 'these'} first, then Roomplan can fill the rooms.</p>
</div>
<ul class="flex max-w-155 flex-col gap-2">
	{#each problems as { step, text }, i (i)}
		<li class="flex items-center gap-3 rounded-xl bg-white p-3 pl-4">
			<span class="min-w-0 flex-1 wrap-anywhere">{text}</span>
			<a href={routes[step]} class="outline-button" aria-label="Fix: {text}">Fix</a>
		</li>
	{/each}
</ul>
