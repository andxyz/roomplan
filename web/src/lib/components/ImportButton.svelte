<script lang="ts">
	type Props = { accept: string; label: string; onfile: (file: File) => void };

	let { accept, label, onfile }: Props = $props();
	let input: HTMLInputElement;

	function read() {
		if (input.files?.[0]) onfile(input.files[0]);
		input.value = ''; // the same file can come again after a correction
	}
</script>

<button type="button" class="outline-button" onclick={() => input.click()}>Import a file</button>
<input type="file" class="hidden" {accept} aria-label={label} bind:this={input} onchange={read} />
