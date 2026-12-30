<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { trip } from '#lib/trip.svelte.ts';
	import Icon from './Icon.svelte';

	let open = $state(false);
	let menu: HTMLElement;
	let toggle: HTMLButtonElement;
	let input: HTMLInputElement;

	async function openFile() {
		const file = input.files?.[0];
		if (file && (await trip.open(file))) await goto(resolve('/rooms'));
		input.value = '';
	}

	async function startNew(students: string[] = []) {
		open = false;
		if (trip.startNew(students)) await goto(resolve('/'));
	}

	function close(event: KeyboardEvent) {
		if (event.key !== 'Escape' || !open) return;
		open = false;
		toggle.focus();
	}
</script>

<svelte:window
	onkeydown={close}
	onclick={(event: MouseEvent) => !menu.contains(event.target as Node) && (open = false)}
/>

<div class="flex items-center">
	<button
		type="button"
		class={['outline-button', trip.downloaded && 'gap-1.5 border-transparent bg-transparent']}
		onclick={() => trip.download()}
	>
		{#if trip.downloaded}<Icon name="check" />Downloaded{:else}Download plan file{/if}
	</button>
	<div class="relative" bind:this={menu}>
		<button
			type="button"
			class="icon-button"
			aria-label="More"
			aria-expanded={open}
			bind:this={toggle}
			onclick={() => (open = !open)}
		>
			<Icon name="more" />
		</button>
		{#if open}
			<ul class="absolute top-full right-0 z-10 mt-1 w-max rounded-xl border border-room bg-white p-1 shadow-lg">
				<li>
					<button type="button" class="menu-button" onclick={() => ((open = false), input.click())}>
						Open plan file
					</button>
				</li>
				<li><button type="button" class="menu-button" onclick={() => startNew()}>New trip</button></li>
				{#if trip.plan.students.length}
					<li>
						<button type="button" class="menu-button" onclick={() => startNew(trip.plan.students)}>
							New trip with these students
						</button>
					</li>
				{/if}
			</ul>
		{/if}
	</div>
	<input type="file" class="hidden" aria-label="Plan file" bind:this={input} onchange={openFile} />
</div>
