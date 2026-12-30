<script lang="ts">
	import { page } from '$app/state';
	import { resolve } from '$app/paths';
	import { months } from '#lib/months.ts';
	import { trip } from '#lib/trip.svelte.ts';

	const problems = $derived(trip.problems.length);
	const steps = $derived.by(() => {
		const [year, month] = trip.plan.month.split('-');
		return [
			{ href: resolve('/'), name: 'Trip', sub: `${months[Number(month) - 1]?.slice(0, 3) ?? ''} ${year}` },
			{ href: resolve('/students'), name: 'Students', sub: trip.plan.students.length },
			{ href: resolve('/hotels'), name: 'Hotels', sub: trip.plan.hotels.length },
			{ href: resolve('/rooms'), name: 'Rooms', sub: problems ? `${problems} to fix` : 'Ready', warn: problems > 0 }
		];
	});
</script>

<nav aria-label="Trip steps" class="flex gap-1 rounded-xl bg-white p-1">
	{#each steps as { href, name, sub, warn } (href)}
		{const current = $derived(page.url.pathname === href)}
		<a
			{href}
			aria-current={current ? 'step' : undefined}
			class={[
				'flex h-14 min-w-0 flex-1 flex-col items-center justify-center rounded-lg px-0.5',
				current && 'bg-primary text-white'
			]}
		>
			<span class="leading-5.5 font-semibold">{name}</span>
			<span class={['text-sm leading-4.5', !current && (warn ? 'text-warn' : 'text-muted')]}>{sub}</span>
		</a>
	{/each}
</nav>
