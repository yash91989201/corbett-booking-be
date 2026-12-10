<script lang="ts">
	import type { ComponentProps } from 'svelte';
	import { TimePicker } from '#lib/components/ui/picker/index.js';
	import FormField, { type FormFieldControlAttrs, type FormFieldProps } from './form-field.svelte';

	type Props = FormFieldProps &
		Omit<ComponentProps<typeof TimePicker>, keyof FormFieldProps | keyof FormFieldControlAttrs | 'ref'>;

	let {
		id,
		class: className,
		label,
		description,
		descriptionId,
		hint,
		errorId,
		errors,
		invalid,
		value = $bindable(''),
		...props
	}: Props = $props();
</script>

<FormField {id} class={className} {label} {description} {descriptionId} {hint} {errorId} {errors} {invalid}>
	{#snippet children(attrs)}
		<TimePicker aria-label={label} {id} bind:value {...props} {...attrs} />
	{/snippet}
</FormField>
