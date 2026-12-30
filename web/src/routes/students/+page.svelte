<script lang="ts">
	import { resolve } from '$app/paths';
	import FileHelp from '#lib/components/FileHelp.svelte';
	import Icon from '#lib/components/Icon.svelte';
	import ImportButton from '#lib/components/ImportButton.svelte';
	import StepNote from '#lib/components/StepNote.svelte';
	import StepProblems from '#lib/components/StepProblems.svelte';
	import { nameKey, repeatedKeys } from '#lib/plan.ts';
	import { trip } from '#lib/trip.svelte.ts';

	let name = $state('');
	let input: HTMLInputElement;

	const students = $derived(trip.plan.students);
	const repeated = $derived(repeatedKeys(students));

	function add(event: SubmitEvent) {
		event.preventDefault();
		if (name.trim()) students.push(name);
		name = '';
		input.focus();
	}

	function paste(event: ClipboardEvent) {
		if (trip.pasteStudents(event.clipboardData?.getData('text') ?? '')) event.preventDefault();
	}

	const example = 'name\nAvery Example\nBlake Example';
</script>

<svelte:head><title>Students · Roomplan</title></svelte:head>

<div class="flex flex-col gap-2">
	<h1 class="title">Students</h1>
	<p class="max-w-155 text-muted">
		Spell each name the same way as on earlier trips, so Roomplan recognizes who has already shared a room.
	</p>
</div>

<div class="flex flex-col gap-3">
	<form class="flex max-w-120 items-end gap-2" onsubmit={add}>
		<label class="field-label flex-1">
			Add a name, or paste a list
			<input class="field" autocomplete="off" bind:this={input} bind:value={name} onpaste={paste} />
		</label>
		<button class="outline-button">Add</button>
	</form>
	<div class="flex flex-wrap gap-2">
		<ImportButton accept=".csv,.txt" label="Student file" onfile={(file: File) => trip.importStudents(file)} />
		{#if students.length}
			<button
				type="button"
				class="outline-button border-transparent bg-transparent"
				onclick={() => trip.removeStudents()}
			>
				Remove all
			</button>
		{/if}
	</div>
	<StepNote step="students" />
	<StepProblems step="students" />
</div>

{#if students.length}
	<ol class="[columns:180px] gap-4 rounded-xl bg-white py-2 pr-1 pl-4">
		{#each students, i}
			{const key = $derived(nameKey(students[i]))}
			<li class="flex h-11 break-inside-avoid items-center">
				<span class="w-6 flex-none text-sm text-muted tabular-nums">{i + 1}</span>
				<input
					class={[
						'h-10 min-w-0 flex-1 rounded-md border px-2',
						!key || repeated.has(key) ? 'border-warn' : 'border-[#c3d0ca]'
					]}
					aria-label="Student {i + 1}"
					autocomplete="off"
					bind:value={students[i]}
				/>
				{#if repeated.has(key)}<span class="flex-none pl-1.5 text-sm font-semibold text-warn">repeat</span>{/if}
				<button
					type="button"
					class="icon-button"
					aria-label="Remove {students[i] || `student ${i + 1}`}"
					onclick={() => students.splice(i, 1)}
				>
					<Icon name="close" />
				</button>
			</li>
		{/each}
	</ol>
{/if}

<FileHelp
	title="What the file should look like"
	text="A CSV with a “name” column, or a text file with one name per line. From Excel, save as CSV UTF-8."
	{example}
/>

<a href={resolve('/hotels')} class="primary-button w-full max-w-89.5">Next: Hotels</a>
