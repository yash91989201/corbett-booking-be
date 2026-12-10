<script lang="ts" module>
	import type { Popover as PopoverPrimitive } from 'bits-ui';

	export type PickerTriggerProps = Omit<
		PopoverPrimitive.TriggerProps,
		'child' | 'children' | 'type' | 'value' | 'aria-required' | 'openOnHover' | 'openDelay' | 'closeDelay'
	> & { required?: boolean };
</script>

<script lang="ts">
	import type { Snippet } from 'svelte';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Popover from '#lib/components/ui/popover/index.js';
	import { cn } from '#lib/utils.js';

	let {
		ref = $bindable(null),
		class: className,
		required,
		children,
		...restProps
	}: PickerTriggerProps & { children: Snippet } = $props();
</script>

<Popover.Trigger bind:ref aria-required={required ? 'true' : undefined} {...restProps}>
	{#snippet child({ props })}
		<Button
			{...props}
			variant="outline"
			class={cn(
				'w-full rounded-3xl border-transparent bg-input/50 font-normal hover:bg-input/60 dark:bg-input/50 dark:hover:bg-input/60',
				className
			)}
		>
			{@render children()}
		</Button>
	{/snippet}
</Popover.Trigger>
