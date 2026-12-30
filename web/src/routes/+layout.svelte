<script lang="ts">
	import '../app.css';
	import { afterNavigate } from '$app/navigation';
	import favicon from '#lib/assets/favicon.svg';
	import StepBar from '#lib/components/StepBar.svelte';
	import { trip } from '#lib/trip.svelte.ts';
	import type { LayoutProps } from './$types';

	let { data, children }: LayoutProps = $props();

	$effect(() => trip.store());
	afterNavigate(() => trip.dismiss());
</script>

<svelte:head>
	<link rel="icon" href={favicon} />
</svelte:head>

<div class="mx-auto flex max-w-[1200px] flex-col gap-6">
	<header class="flex flex-col gap-3">
		<p class="font-display text-lg font-bold text-primary">Roomplan</p>
		<StepBar />
	</header>
	<main class="flex flex-col gap-6">
		{@render children()}
	</main>
	<footer class={data.missing ? 'font-semibold text-warn' : 'text-sm text-muted'}>{data.version}</footer>
</div>
