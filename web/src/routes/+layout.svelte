<script lang="ts">
	import '../app.css';
	import favicon from '#lib/assets/favicon.svg';
	import type { LayoutProps } from './$types';

	let { children }: LayoutProps = $props();
</script>

<svelte:head>
	<title>Roomplan</title>
	<link rel="icon" href={favicon} />
</svelte:head>

<div class="mx-auto flex max-w-[1200px] flex-col gap-6">
	<header class="font-display text-lg font-bold text-primary">Roomplan</header>
	{@render children()}
</div>
