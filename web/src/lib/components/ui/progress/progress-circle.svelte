<script lang="ts">
	import { Progress as ProgressPrimitive } from 'bits-ui';
	import { cn, type WithoutChildrenOrChild } from '#lib/utils.js';

	const RADIUS = 15.5;
	const CIRCUMFERENCE = 2 * Math.PI * RADIUS;

	let {
		ref = $bindable(null),
		value,
		max = 100,
		label,
		'aria-label': ariaLabel,
		class: className,
		labelClass = 'text-[10px] font-semibold tabular-nums',
		trackClass = 'text-border',
		progressClass = 'text-primary',
		strokeWidth = 3,
		...restProps
	}: WithoutChildrenOrChild<ProgressPrimitive.RootProps> & {
		label?: string;
		labelClass?: string;
		trackClass?: string;
		progressClass?: string;
		strokeWidth?: number;
	} = $props();

	const percent = $derived(
		Math.min(100, Math.max(0, ((value ?? 0) / (max > 0 ? max : 1)) * 100))
	);
	const dashOffset = $derived(CIRCUMFERENCE - (percent / 100) * CIRCUMFERENCE);
</script>

<ProgressPrimitive.Root
	bind:ref
	data-slot="progress-circle"
	{value}
	{max}
	aria-label={ariaLabel}
	class={cn('relative grid shrink-0 place-items-center', className)}
	{...restProps}
>
	<svg viewBox="0 0 36 36" class="size-full -rotate-90" aria-hidden="true">
		<circle
			cx="18"
			cy="18"
			r={RADIUS}
			fill="none"
			stroke="currentColor"
			stroke-width={strokeWidth}
			class={cn('text-border', trackClass)}
		/>
		<circle
			cx="18"
			cy="18"
			r={RADIUS}
			fill="none"
			stroke="currentColor"
			stroke-width={strokeWidth}
			stroke-linecap="round"
			stroke-dasharray={CIRCUMFERENCE}
			stroke-dashoffset={dashOffset}
			class={cn('text-primary transition-[stroke-dashoffset] duration-300', progressClass)}
		/>
	</svg>
	{#if label}
		<span class={cn('absolute inset-0 grid place-items-center', labelClass)} aria-hidden="true">
			{label}
		</span>
	{/if}
</ProgressPrimitive.Root>
