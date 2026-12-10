<script lang="ts">
	import type { HTMLInputAttributes, HTMLInputTypeAttribute } from 'svelte/elements';
	import { Input } from '#lib/components/ui/input/index.js';
	import { useFieldContext } from './contexts.js';
	import FormBase from './form-base.svelte';
	import type { FormControlProps } from './types.js';

	type InputType = Exclude<HTMLInputTypeAttribute, 'file'>;
	type Props = FormControlProps &
		Omit<
			HTMLInputAttributes,
			| 'id'
			| 'name'
			| 'value'
			| 'oninput'
			| 'onblur'
			| 'aria-invalid'
			| 'aria-describedby'
			| 'type'
			| 'files'
		> & { type?: InputType };

	const field = useFieldContext<string>();
	let { label, description, hint, id = field.name, ...props }: Props = $props();

	const errorId = $derived(`${id}-error`);
	const invalid = $derived(field.state.meta.isTouched && !field.state.meta.isValid);
</script>

<FormBase {id} {errorId} {label} {description} {hint}>
	<Input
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
