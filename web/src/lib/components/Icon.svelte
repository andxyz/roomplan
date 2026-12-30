<script lang="ts">
	const paths = {
		close: 'M4.5 4.5l9 9M13.5 4.5l-9 9',
		up: 'M9 14V4M4.5 8.5L9 4l4.5 4.5',
		down: 'M9 4v10M4.5 9.5L9 14l4.5-4.5',
		minus: 'M4 9h10',
		plus: 'M4 9h10M9 4v10',
		check: 'M4 9.5l3.5 3.5L14 5.5',
		more: 'M9 4h.01M9 9h.01M9 14h.01'
	};

	let { name }: { name: keyof typeof paths } = $props();
</script>

<svg
	aria-hidden="true"
	width="18"
	height="18"
	viewBox="0 0 18 18"
	fill="none"
	stroke="currentColor"
	stroke-width={name === 'more' ? 3 : 1.8}
	stroke-linecap="round"
	stroke-linejoin="round"
>
	<path d={paths[name]} />
</svg>
