<script lang="ts">
	let { title, text, example }: { title: string; text: string; example: string } = $props();
</script>

<details>
	<summary class="disclosure">{title}</summary>
	<div class="flex max-w-120 flex-col gap-2">
		<p>{text}</p>
		<pre class="rounded-lg bg-white p-3 font-mono text-sm whitespace-pre-wrap">{example}</pre>
	</div>
</details>
