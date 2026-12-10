<script lang="ts">
	import { onDestroy } from 'svelte';
	import { api, ApiError } from '#lib/api.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as AlertDialog from '#lib/components/ui/alert-dialog/index.js';
	import * as Dialog from '#lib/components/ui/dialog/index.js';
	import { notifyError, notifySuccess } from '#lib/notify.js';
	import type { DocumentSide, PassengerSummary } from '#lib/types.js';

	let {
		bookingId,
		passenger,
		canManage = false,
		onchange
	}: {
		bookingId: string;
		passenger: PassengerSummary;
		canManage?: boolean;
		onchange?: () => void | Promise<void>;
	} = $props();

	const sideLabels: Record<DocumentSide, string> = { FRONT: 'Front', BACK: 'Back' };
	const sides: DocumentSide[] = ['FRONT', 'BACK'];
	const attached = $derived({
		FRONT: passenger.documents.front,
		BACK: passenger.documents.back
	});

	function path(side: DocumentSide): string {
		return `/api/v1/bookings/${encodeURIComponent(bookingId)}/passengers/${encodeURIComponent(passenger.id)}/documents/${side}`;
	}

	let fileInput: HTMLInputElement | undefined = $state();
	let previewOpen = $state(false);
	let previewUrl = $state<string | null>(null);
	let previewSide = $state<DocumentSide>('FRONT');
	let loadingSide = $state<DocumentSide | null>(null);
	let error = $state('');

	let uploadOpen = $state(false);
	let uploadSide = $state<DocumentSide>('FRONT');
	let uploadFile = $state<File | null>(null);
	let uploadUrl = $state<string | null>(null);
	let saving = $state(false);

	let removeOpen = $state(false);
	let removeSide = $state<DocumentSide>('FRONT');
	let removing = $state(false);

	function releasePreview() {
		if (previewUrl) {
			URL.revokeObjectURL(previewUrl);
		}
		previewUrl = null;
	}

	function releaseUpload() {
		if (uploadUrl) {
			URL.revokeObjectURL(uploadUrl);
		}
		uploadUrl = null;
		uploadFile = null;
	}

	async function openPreview(side: DocumentSide) {
		loadingSide = side;
		error = '';
		try {
			const blob = await api.getBlob(path(side));
			releasePreview();
			previewSide = side;
			previewUrl = URL.createObjectURL(blob);
			previewOpen = true;
		} catch (cause) {
			error =
				cause instanceof ApiError ? cause.message : 'The document could not be read.';
		} finally {
			loadingSide = null;
		}
	}

	function chooseFile(side: DocumentSide) {
		uploadSide = side;
		fileInput?.click();
	}

	function fileChosen(event: Event) {
		const input = event.currentTarget as HTMLInputElement;
		const file = input.files?.[0] ?? null;
		input.value = '';
		if (!file) {
			return;
		}
		error = '';
		if (file.size < 30 * 1024 || file.size > 2 * 1024 * 1024) {
			error = 'Image must be between 30 KB and 2 MB.';
			notifyError('Invalid image size', error);
			return;
		}
		if (file.type !== 'image/jpeg' && file.type !== 'image/png') {
			error = 'Choose a JPEG or PNG image.';
			notifyError('Unsupported image', error);
			return;
		}
		releaseUpload();
		uploadFile = file;
		uploadUrl = URL.createObjectURL(file);
		uploadOpen = true;
	}

	async function saveUpload() {
		if (!uploadFile) {
			return;
		}
		saving = true;
		error = '';
		try {
			await api.put(path(uploadSide), { raw: uploadFile, contentType: uploadFile.type });
			notifySuccess(
				'Document saved',
				`${sideLabels[uploadSide]} image is attached to ${passenger.name}.`
			);
			uploadOpen = false;
			releaseUpload();
			await onchange?.();
		} catch (cause) {
			error =
				cause instanceof ApiError
					? (cause.fields.document ?? cause.message)
					: 'The document could not be saved.';
		} finally {
			saving = false;
		}
	}

	async function confirmRemove() {
		removing = true;
		error = '';
		try {
			await api.delete(path(removeSide));
			removeOpen = false;
			notifySuccess('Document removed', `${sideLabels[removeSide]} image was detached.`);
			await onchange?.();
		} catch (cause) {
			error =
				cause instanceof ApiError ? cause.message : 'The document could not be removed.';
		} finally {
			removing = false;
		}
	}

	onDestroy(() => {
		releasePreview();
		releaseUpload();
	});
</script>

<div class="space-y-2">
	{#each sides as side (side)}
		<div class="flex flex-wrap items-center gap-2">
			<span class="w-11 text-xs font-medium text-muted-foreground">{sideLabels[side]}</span>
			<span class="mr-1 text-xs text-muted-foreground">
				{attached[side] ? 'Attached' : 'Not attached'}
			</span>
			<div class="flex flex-wrap gap-1">
				{#if attached[side]}
					<Button
						variant="outline"
						size="xs"
						disabled={loadingSide === side}
						onclick={() => openPreview(side)}
					>
						{loadingSide === side ? 'Loading…' : 'View'}
					</Button>
				{/if}
				{#if canManage}
					<Button variant="outline" size="xs" onclick={() => chooseFile(side)}>
						{attached[side] ? 'Replace' : 'Upload'}
					</Button>
					{#if attached[side]}
						<Button
							variant="destructive"
							size="xs"
							onclick={() => {
								removeSide = side;
								removeOpen = true;
							}}
						>
							Remove
						</Button>
					{/if}
				{/if}
			</div>
		</div>
	{/each}
	{#if error}
		<p class="text-xs text-destructive">{error}</p>
	{/if}
</div>

<input
	bind:this={fileInput}
	type="file"
	accept="image/jpeg,image/png"
	class="hidden"
	onchange={fileChosen}
/>

<Dialog.Root
	bind:open={previewOpen}
	onOpenChange={(open) => {
		if (!open) {
			releasePreview();
		}
	}}
>
	<Dialog.Content class="sm:max-w-2xl">
		<Dialog.Header>
			<Dialog.Title>{passenger.name} · {sideLabels[previewSide]} document</Dialog.Title>
		</Dialog.Header>
		{#if previewUrl}
			<img
				src={previewUrl}
				alt={`${sideLabels[previewSide]} document for ${passenger.name}`}
				class="max-h-[70vh] w-full rounded-lg border object-contain"
			/>
		{/if}
	</Dialog.Content>
</Dialog.Root>

<Dialog.Root
	bind:open={uploadOpen}
	onOpenChange={(open) => {
		if (!open) {
			releaseUpload();
		}
	}}
>
	<Dialog.Content class="sm:max-w-lg">
		<Dialog.Header>
			<Dialog.Title>{attached[uploadSide] ? 'Replace' : 'Attach'} {sideLabels[uploadSide]} document</Dialog.Title>
			<Dialog.Description>
				JPEG or PNG, between 30 KB and 2 MB. A failed upload leaves the current image in place.
			</Dialog.Description>
		</Dialog.Header>
		{#if uploadUrl}
			<img
				src={uploadUrl}
				alt="Selected image for {passenger.name}"
				class="max-h-[50vh] w-full rounded-lg border object-contain"
			/>
		{/if}
		<Dialog.Footer>
			<Button variant="outline" onclick={() => (uploadOpen = false)}>Cancel</Button>
			<Button disabled={saving || !uploadFile} onclick={saveUpload}>
				{saving ? 'Saving…' : 'Save image'}
			</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>

<AlertDialog.Root bind:open={removeOpen}>
	<AlertDialog.Content>
		<AlertDialog.Header>
			<AlertDialog.Title>Remove this document?</AlertDialog.Title>
			<AlertDialog.Description>
				The {sideLabels[removeSide].toLowerCase()} image for {passenger.name} becomes inaccessible
				immediately.
			</AlertDialog.Description>
		</AlertDialog.Header>
		<AlertDialog.Footer>
			<AlertDialog.Cancel>Cancel</AlertDialog.Cancel>
			<AlertDialog.Action variant="destructive" disabled={removing} onclick={confirmRemove}>
				{removing ? 'Removing…' : 'Remove'}
			</AlertDialog.Action>
		</AlertDialog.Footer>
	</AlertDialog.Content>
</AlertDialog.Root>
