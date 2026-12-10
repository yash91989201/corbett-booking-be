<script lang="ts">
	import type { Snippet } from 'svelte';
	import * as Attachment from '#lib/components/ui/attachment/index.js';
	import { formatFileSize } from '#lib/format.js';
	import ImagePlusIcon from '@lucide/svelte/icons/image-plus';
	import RefreshCwIcon from '@lucide/svelte/icons/refresh-cw';
	import Trash2Icon from '@lucide/svelte/icons/trash-2';
	import { useFieldContext } from './contexts.js';
	import FormBase from './form-base.svelte';
	import type { FormControlProps } from './types.js';

	type Props = FormControlProps & {
		accept?: string;
		capture?: boolean | 'user' | 'environment';
		children?: Snippet;
		multiple?: boolean;
		// card shows a rectangular preview like a physical identity document.
		variant?: Attachment.AttachmentVariant;
	};

	const field = useFieldContext<File[]>();
	let {
		label,
		description,
		id = field.name,
		accept,
		capture,
		children,
		multiple,
		variant = 'default'
	}: Props = $props();

	let input = $state<HTMLInputElement | null>(null);
	let preview = $state<string | null>(null);
	const errorId = $derived(`${id}-error`);
	const invalid = $derived(field.state.meta.isTouched && !field.state.meta.isValid);
	const first = $derived((field.state.value ?? [])[0]);
	const attachmentState = $derived(
		variant === 'card' ? (invalid ? 'error' : first ? 'done' : 'idle') : 'idle'
	);

	$effect(() => {
		if (!first) {
			preview = null;
			return;
		}
		const url = URL.createObjectURL(first);
		preview = url;
		return () => URL.revokeObjectURL(url);
	});

	function change(event: Event & { currentTarget: HTMLInputElement }) {
		const files = Array.from(event.currentTarget.files ?? []);
		field.handleChange(multiple ? [...(field.state.value ?? []), ...files] : files);
		event.currentTarget.value = '';
	}

	function clearFile(event: MouseEvent) {
		event.stopPropagation();
		field.handleChange([]);
		if (input) input.value = '';
	}
</script>

<FormBase {id} {errorId} {label} {description}>
	<Attachment.Group>
		{@render children?.()}
		<Attachment.Root state={attachmentState} {variant}>
			<Attachment.Trigger
				id={id}
				aria-invalid={invalid ? 'true' : undefined}
				aria-describedby={invalid ? errorId : undefined}
				onblur={field.handleBlur}
				onclick={() => input?.click()}
			/>
			{#if variant === 'card'}
				<Attachment.Media variant="id">
					{#if first && preview}
						<img src={preview} alt="" />
					{:else}
						<ImagePlusIcon />
					{/if}
				</Attachment.Media>
				<Attachment.Content>
					<div class="flex items-start justify-between gap-2 px-0.5">
						<div class="min-w-0">
							<Attachment.Title>{first ? first.name : `Upload ${label.toLowerCase()}`}</Attachment.Title>
							<Attachment.Description>
								{first
									? formatFileSize(first.size)
									: multiple
										? 'Choose one or more files'
										: 'Choose a file'}
							</Attachment.Description>
						</div>
						{#if first}
							<Attachment.Actions class="gap-1">
								<Attachment.Action
									aria-label="Replace file"
									title="Replace file"
									onclick={() => input?.click()}
								>
									<RefreshCwIcon />
								</Attachment.Action>
								<Attachment.Action
									aria-label="Delete file"
									title="Delete file"
									onclick={clearFile}
								>
									<Trash2Icon />
								</Attachment.Action>
							</Attachment.Actions>
						{/if}
					</div>
				</Attachment.Content>
			{:else}
				<Attachment.Content>
					<Attachment.Title>
						{multiple ? 'Upload files' : 'Upload file'}
					</Attachment.Title>
				</Attachment.Content>
			{/if}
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
