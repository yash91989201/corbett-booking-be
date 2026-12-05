<script lang="ts">
	import type { Snippet } from 'svelte';
	import * as Field from '#lib/components/ui/field/index.js';
	import { useFieldContext } from './contexts.js';

	let {
		id,
		errorId,
		label,
		description,
		horizontal = false,
		controlFirst = false,
		children
	}: {
		id: string;
		errorId: string;
		label: string;
		description?: string;
		horizontal?: boolean;
		controlFirst?: boolean;
		children: Snippet;
	} = $props();

	const field = useFieldContext();
	const invalid = $derived(field.state.meta.isTouched && !field.state.meta.isValid);
	const errors = $derived(
		field.state.meta.errors.filter(Boolean).map((error) =>
			typeof error === 'string' ? { message: error } : (error as { message?: string })
		)
	);
</script>

<Field.Field
	data-invalid={invalid ? 'true' : undefined}
	orientation={horizontal ? 'horizontal' : undefined}
>
	{#if controlFirst}
		{@render children()}
		<Field.Content>
			<Field.Label for={id}>{label}</Field.Label>
			{#if description}
				<Field.Description>{description}</Field.Description>
			{/if}
			<Field.Error id={errorId} {errors} />
		</Field.Content>
	{:else}
		<Field.Content>
			<Field.Label for={id}>{label}</Field.Label>
			{#if description}
				<Field.Description>{description}</Field.Description>
			{/if}
		</Field.Content>
		{@render children()}
		<Field.Error id={errorId} {errors} />
	{/if}
</Field.Field>
