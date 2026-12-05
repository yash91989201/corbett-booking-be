<script lang="ts">
	import type { Snippet } from 'svelte';
	import * as InputGroup from '#lib/components/ui/input-group/index.js';
	import { cn } from '#lib/utils.js';
	import { useFieldContext } from './contexts.js';
	import FormBase from './form-base.svelte';
	import type { FormControlProps } from './types.js';

	type Props = FormControlProps & {
		children: Snippet;
		class?: string;
	};

	const field = useFieldContext<string>();
	let { label, description, id = field.name, class: className, children }: Props = $props();

	const errorId = $derived(`${id}-error`);
	const invalid = $derived(field.state.meta.isTouched && !field.state.meta.isValid);
</script>

<FormBase {id} {errorId} {label} {description}>
	<InputGroup.Root
		class={cn('overflow-hidden', className)}
		data-invalid={invalid ? 'true' : undefined}
	>
		{@render children()}
	</InputGroup.Root>
</FormBase>
