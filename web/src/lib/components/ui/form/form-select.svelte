<script lang="ts">
	import type { Snippet } from 'svelte';
	import * as Select from '#lib/components/ui/select/index.js';
	import { useFieldContext } from './contexts.js';
	import FormBase from './form-base.svelte';
	import type { FormControlProps } from './types.js';

	type SelectItemData = {
		value: string;
		label: string;
		disabled?: boolean;
	};

	type Props = FormControlProps & {
		children?: Snippet;
		class?: string;
		disabled?: boolean;
		items?: SelectItemData[];
		placeholder?: string;
		required?: boolean;
		size?: 'sm' | 'default';
	};

	const field = useFieldContext<string>();
	let {
		label,
		description,
		id = field.name,
		children,
		class: className,
		disabled,
		items,
		placeholder,
		required,
		size
	}: Props = $props();

	const errorId = $derived(`${id}-error`);
	const invalid = $derived(field.state.meta.isTouched && !field.state.meta.isValid);
</script>

<FormBase {id} {errorId} {label} {description}>
	<Select.Root
		type="single"
		name={field.name}
		value={field.state.value}
		onValueChange={(value) => field.handleChange(value ?? '')}
		{items}
		{disabled}
		{required}
	>
		<Select.Trigger
			{id}
			aria-invalid={invalid ? 'true' : undefined}
			aria-describedby={invalid ? errorId : undefined}
			onblur={field.handleBlur}
			{size}
			class={className}
		>
			<Select.Value {placeholder} />
		</Select.Trigger>
		<Select.Content>
			{@render children?.()}
		</Select.Content>
	</Select.Root>
</FormBase>
