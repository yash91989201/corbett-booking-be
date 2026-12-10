<script lang="ts" module>
	import type { FormControlProps } from './types.js';

	export type FormFieldProps = FormControlProps & {
		id: string;
		class?: string;
		descriptionId?: string;
		errorId?: string;
		errors?: { message?: string }[];
		invalid?: boolean;
	};

	export type FormFieldControlAttrs = {
		'aria-describedby'?: string;
		'aria-invalid'?: 'true';
	};
</script>

<script lang="ts">
	import type { Snippet } from 'svelte';
	import * as Field from '#lib/components/ui/field/index.js';

	let {
		id,
		class: className,
		label,
		description,
		descriptionId = `${id}-description`,
		hint,
		errorId = `${id}-error`,
		errors,
		invalid,
		children
	}: FormFieldProps & { children: Snippet<[FormFieldControlAttrs]> } = $props();

	const visibleErrors = $derived(errors?.filter((error) => error.message));
	const hasError = $derived(!!visibleErrors?.length);
	const isInvalid = $derived(invalid || hasError ? 'true' : undefined);
	const describedby = $derived(
		description ? `${descriptionId}${hasError ? ` ${errorId}` : ''}` : hasError ? errorId : undefined
	);
</script>

<Field.Field class={className} data-invalid={isInvalid}>
	{#if hint}
		<div class="flex items-center gap-1">
			<Field.Label for={id}>{label}</Field.Label>
			{@render hint()}
		</div>
	{:else}
		<Field.Label for={id}>{label}</Field.Label>
	{/if}
	{@render children({ 'aria-invalid': isInvalid, 'aria-describedby': describedby })}
	{#if description}
		<Field.Description id={descriptionId}>{description}</Field.Description>
	{/if}
	<Field.Error id={errorId} errors={visibleErrors} />
</Field.Field>
