<script lang="ts">
	import type { ComponentProps } from 'svelte';
	import * as InputGroup from '#lib/components/ui/input-group/index.js';
	import { useFieldContext } from './contexts.js';

	type Props = {
		id?: string;
	} & Omit<
		ComponentProps<typeof InputGroup.Textarea>,
		'id' | 'name' | 'value' | 'oninput' | 'onblur' | 'aria-invalid' | 'aria-describedby'
	>;

	const field = useFieldContext<string>();
	let { id = field.name, ...props }: Props = $props();

	const errorId = $derived(`${id}-error`);
	const invalid = $derived(field.state.meta.isTouched && !field.state.meta.isValid);
</script>

<InputGroup.Textarea
	{...props}
	{id}
	name={field.name}
	value={field.state.value}
	onblur={field.handleBlur}
	oninput={(event) => field.handleChange(event.currentTarget.value)}
	aria-invalid={invalid ? 'true' : undefined}
	aria-describedby={invalid ? errorId : undefined}
/>
