<script lang="ts">
	import type { ComponentProps, Snippet } from 'svelte';
	import { DatePicker } from '#lib/components/ui/picker/index.js';
	import FormField, { type FormFieldControlAttrs, type FormFieldProps } from './form-field.svelte';

	type Props = FormFieldProps &
		Omit<ComponentProps<typeof DatePicker>, keyof FormFieldProps | keyof FormFieldControlAttrs | 'ref'> & {
			layout?: Snippet<[Snippet, FormFieldControlAttrs]>;
		};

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
		layout,
		...props
	}: Props = $props();
</script>

<FormField {id} class={className} {label} {description} {descriptionId} {hint} {errorId} {errors} {invalid}>
	{#snippet children(attrs)}
		{#snippet control()}
			<DatePicker {id} bind:value {...props} {...attrs} />
		{/snippet}
		{#if layout}
			{@render layout(control, attrs)}
		{:else}
			{@render control()}
		{/if}
	{/snippet}
</FormField>
