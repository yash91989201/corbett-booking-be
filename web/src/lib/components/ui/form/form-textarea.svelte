<script lang="ts">
	import type { ComponentProps } from 'svelte';
	import { Textarea } from '#lib/components/ui/textarea/index.js';
	import { useFieldContext } from './contexts.js';
	import FormBase from './form-base.svelte';
	import type { FormControlProps } from './types.js';

	type Props = FormControlProps &
		Omit<
			ComponentProps<typeof Textarea>,
			'id' | 'name' | 'value' | 'oninput' | 'onblur' | 'aria-invalid' | 'aria-describedby'
		>;

	const field = useFieldContext<string>();
	let { label, description, id = field.name, ...props }: Props = $props();

	const errorId = $derived(`${id}-error`);
	const invalid = $derived(field.state.meta.isTouched && !field.state.meta.isValid);
</script>

<FormBase {id} {errorId} {label} {description}>
	<Textarea
		{...props}
		{id}
		name={field.name}
		value={field.state.value}
		onblur={field.handleBlur}
		oninput={(event) => field.handleChange(event.currentTarget.value)}
		aria-invalid={invalid ? 'true' : undefined}
		aria-describedby={invalid ? errorId : undefined}
	/>
</FormBase>
