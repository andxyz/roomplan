<script lang="ts">
	import Icon from './Icon.svelte';

	type Props = { value: number; label: string; less: string; more: string };

	let { value = $bindable(), label, less, more }: Props = $props();
</script>

<div class="flex h-11 flex-none overflow-hidden rounded-lg border border-line bg-white">
	<button type="button" class="step-button" aria-label={less} disabled={value <= 1} onclick={() => value--}>
		<Icon name="minus" />
	</button>
	<input
		class="w-11 text-center font-semibold -outline-offset-2"
		inputmode="numeric"
		aria-label={label}
		bind:value={() => value || '', (text) => (value = Number(String(text).replace(/\D/g, '').slice(0, 2)))}
	/>
	<button type="button" class="step-button" aria-label={more} disabled={value >= 99} onclick={() => value++}>
		<Icon name="plus" />
	</button>
</div>
