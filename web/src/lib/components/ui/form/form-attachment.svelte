<script lang="ts">
	import type { Snippet } from 'svelte';
	import * as Attachment from '#lib/components/ui/attachment/index.js';
	import { useFieldContext } from './contexts.js';
	import FormBase from './form-base.svelte';
	import type { FormControlProps } from './types.js';

	type Props = FormControlProps & {
		accept?: string;
		capture?: boolean | 'user' | 'environment';
		children?: Snippet;
		multiple?: boolean;
	};

	const field = useFieldContext<File[]>();
	let {
		label,
		description,
		id = field.name,
		accept,
		capture,
		children,
		multiple
	}: Props = $props();

	let input = $state<HTMLInputElement | null>(null);
	const errorId = $derived(`${id}-error`);
	const invalid = $derived(field.state.meta.isTouched && !field.state.meta.isValid);

	function change(event: Event & { currentTarget: HTMLInputElement }) {
		const files = Array.from(event.currentTarget.files ?? []);
		field.handleChange(multiple ? [...(field.state.value ?? []), ...files] : files);
		event.currentTarget.value = '';
	}
</script>

<FormBase {id} {errorId} {label} {description}>
	<Attachment.Group>
		{@render children?.()}
		<Attachment.Root state="idle">
			<Attachment.Trigger
				id={id}
				aria-invalid={invalid ? 'true' : undefined}
				aria-describedby={invalid ? errorId : undefined}
				onblur={field.handleBlur}
				onclick={() => input?.click()}
			/>
			<Attachment.Content>
				<Attachment.Title>
					{multiple ? 'Upload files' : 'Upload file'}
				</Attachment.Title>
			</Attachment.Content>
			<input
				bind:this={input}
				class="sr-only"
				type="file"
				aria-hidden="true"
				tabindex="-1"
				name={field.name}
				{accept}
				{capture}
				{multiple}
				onchange={change}
			/>
		</Attachment.Root>
	</Attachment.Group>
</FormBase>
