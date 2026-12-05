<script lang="ts">
	import type { ComponentProps } from 'svelte';
	import { Checkbox } from '#lib/components/ui/checkbox/index.js';
	import { useFieldContext } from './contexts.js';
	import FormBase from './form-base.svelte';
	import type { FormControlProps } from './types.js';

	type Props = FormControlProps &
		Omit<
			ComponentProps<typeof Checkbox>,
			'id' | 'name' | 'checked' | 'onCheckedChange' | 'onblur' | 'aria-invalid' | 'aria-describedby'
		>;

	const field = useFieldContext<boolean>();
	let { label, description, id = field.name, ...props }: Props = $props();

	const errorId = $derived(`${id}-error`);
	const invalid = $derived(field.state.meta.isTouched && !field.state.meta.isValid);
</script>

<FormBase {id} {errorId} {label} {description} controlFirst horizontal>
	<Checkbox
		{...props}
		{id}
		name={field.name}
		checked={field.state.value}
		onblur={field.handleBlur}
		onCheckedChange={(checked) => field.handleChange(checked === true)}
		aria-invalid={invalid ? 'true' : undefined}
		aria-describedby={invalid ? errorId : undefined}
	/>
</FormBase>
