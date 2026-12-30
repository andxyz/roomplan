<script lang="ts">
	import { fileName } from '#lib/plan.ts';
	import { trip } from '#lib/trip.svelte.ts';

	let box: HTMLTextAreaElement;
	let copied = $state('');

	function copy() {
		box.select();
		if (document.execCommand('copy')) copied = trip.file; // navigator.clipboard needs HTTPS, which the app does not have
	}
</script>

<details>
	<summary class="disclosure">Plan file for the command line</summary>
	<div class="flex max-w-155 flex-col items-start gap-3">
		<label class="field-label w-full">
			<span class="wrap-anywhere">{fileName(trip.plan)}</span>
			<textarea class="field h-70 resize-y p-3 font-mono text-sm" readonly bind:this={box} value={trip.file}></textarea>
		</label>
		<button type="button" class="outline-button" onclick={copy}>
			{copied === trip.file ? 'Copied' : 'Copy plan file'}
		</button>
	</div>
</details>
