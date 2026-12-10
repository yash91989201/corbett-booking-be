<script lang="ts">
	import { Combobox, type ComboboxOption } from '#lib/components/ui/combobox/index.js';
	import FormField from './form-field.svelte';
	import type { FormControlProps } from './types.js';

	type Props = FormControlProps & {
		id: string;
		name: string;
		class?: string;
		options: ComboboxOption[];
		value?: string;
		placeholder?: string;
		searchPlaceholder?: string;
		emptyText?: string;
		disabled?: boolean;
		required?: boolean;
		descriptionId?: string;
		errorId?: string;
		errors?: { message?: string }[];
		invalid?: boolean;
		onSelect?: (value: string) => void;
	};

	let {
		id,
		name,
		class: className,
		label,
		description,
		descriptionId,
		hint,
		errorId,
		errors,
		invalid,
		options,
		value = $bindable(''),
		placeholder,
		searchPlaceholder,
		emptyText,
		disabled,
		required,
		onSelect
	}: Props = $props();
</script>

<FormField
	{id}
	class={className}
	{label}
	{description}
	{descriptionId}
	{hint}
	{errorId}
	{errors}
	{invalid}
>
	{#snippet children(attrs)}
		<Combobox
			{id}
			{name}
			{options}
			bind:value
			{placeholder}
			{searchPlaceholder}
			{emptyText}
			{disabled}
			{required}
			{onSelect}
			{...attrs}
		/>
	{/snippet}
</FormField>
