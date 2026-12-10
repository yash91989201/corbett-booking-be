<script lang="ts">
	import type { ComponentProps } from 'svelte';
	import { DateRangePicker } from '#lib/components/ui/picker/index.js';
	import FormField, { type FormFieldControlAttrs, type FormFieldProps } from './form-field.svelte';

	type Props = FormFieldProps &
		Omit<ComponentProps<typeof DateRangePicker>, keyof FormFieldProps | keyof FormFieldControlAttrs | 'ref'>;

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
		start = $bindable(''),
		end = $bindable(''),
		...props
	}: Props = $props();
</script>

<FormField {id} class={className} {label} {description} {descriptionId} {hint} {errorId} {errors} {invalid}>
	{#snippet children(attrs)}
		<DateRangePicker aria-label={label} {id} bind:start bind:end {...props} {...attrs} />
	{/snippet}
</FormField>
