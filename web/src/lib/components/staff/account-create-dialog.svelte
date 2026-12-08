<script lang="ts">
	import { onDestroy } from 'svelte';
	import { useQueryClient } from '@tanstack/svelte-query';
	import CheckIcon from '@lucide/svelte/icons/check';
	import CopyIcon from '@lucide/svelte/icons/copy';
	import PlusIcon from '@lucide/svelte/icons/plus';
	import RefreshCwIcon from '@lucide/svelte/icons/refresh-cw';
	import { api } from '#lib/api.js';
	import { createAppForm } from '#lib/components/ui/form/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Dialog from '#lib/components/ui/dialog/index.js';
	import * as Field from '#lib/components/ui/field/index.js';
	import * as InputGroup from '#lib/components/ui/input-group/index.js';
	import { applyApiError, clearApiErrors, focusFirstInvalid } from '#lib/form-errors.js';
	import { notifySuccess } from '#lib/notify.js';
	import type { StaffAccountAnswer } from '#lib/types.js';

	let {
		base,
		targetRole,
		queryKey
	}: {
		base: string;
		targetRole: 'admin' | 'agent';
		queryKey: readonly unknown[];
	} = $props();

	const queryClient = useQueryClient();
	const single = $derived(targetRole === 'admin' ? 'admin' : 'agent');
	const order = ['name', 'email', 'password', 'whatsapp_number'] as const;
	let open = $state(false);
	let busy = false;

	const accountForm = createAppForm(() => ({
		defaultValues: { name: '', email: '', password: '', whatsapp_number: '' },
		onSubmit: async ({ value }) => {
			try {
				await api.post<StaffAccountAnswer>(base, { body: value });
				notifySuccess('Account created', 'The temporary password expires in 24 hours.');
				accountForm.reset();
				open = false;
				await queryClient.invalidateQueries({ queryKey });
			} catch (cause) {
				await applyApiError(
					accountForm,
					cause,
					order,
					'Account could not be created',
					'create-form'
				);
				throw cause;
			}
		}
	}));

	$effect(() => {
		if (open) {
			clearApiErrors(accountForm, order);
		} else {
			accountForm.reset();
		}
	});

	async function submit(event: SubmitEvent) {
		event.preventDefault();
		if (busy) {
			return;
		}
		busy = true;
		clearApiErrors(accountForm, order);
		try {
			await accountForm.handleSubmit();
		} catch {
			// The error is displayed beside its field or on the form.
		}
		await focusFirstInvalid(accountForm, order, 'create-form');
		busy = false;
	}

	let copied = $state(false);
	let copyTimer: ReturnType<typeof setTimeout> | undefined;

	// 18 bytes encode to 24 URL-safe base64 characters without padding.
	function generatePassword(): string {
		const bytes = crypto.getRandomValues(new Uint8Array(18));
		let binary = '';
		for (const byte of bytes) {
			binary += String.fromCharCode(byte);
		}
		return btoa(binary).replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/, '');
	}

	function copyPassword(value: string) {
		if (!value) {
			return;
		}
		navigator.clipboard
			.writeText(value)
			.then(() => {
				copied = true;
				clearTimeout(copyTimer);
				copyTimer = setTimeout(() => (copied = false), 2000);
			})
			.catch(() => {});
	}

	onDestroy(() => clearTimeout(copyTimer));
</script>

<Dialog.Root bind:open>
	<Dialog.Trigger>
		{#snippet child({ props })}
			<Button {...props}>
				<PlusIcon />
				New {single}
			</Button>
		{/snippet}
	</Dialog.Trigger>
	<Dialog.Content class="max-h-[90vh] overflow-y-auto sm:max-w-lg">
		<Dialog.Header>
			<Dialog.Title>New {single}</Dialog.Title>
			<Dialog.Description>
				The new account must choose a permanent password at sign-in. Temporary passwords expire
				after 24 hours.
			</Dialog.Description>
		</Dialog.Header>

		<accountForm.Subscribe selector={(state) => state.isSubmitting}>
			{#snippet children(submitting)}
				<form
					id="create-form"
					class="grid gap-4"
					novalidate
					onsubmit={submit}
					aria-busy={submitting || undefined}
					inert={submitting}
				>
					<accountForm.AppField
						name="name"
						validators={{
							onSubmit: ({ value }) => (value.trim() ? undefined : 'Name is required.')
						}}
					>
						{#snippet children(field)}
							<field.Input id="create-name" label="Name" autocomplete="off" required />
						{/snippet}
					</accountForm.AppField>
					<accountForm.AppField
						name="email"
						validators={{
							onSubmit: ({ value }) => (value.trim() ? undefined : 'Email is required.')
						}}
					>
						{#snippet children(field)}
							<field.Input
								id="create-email"
								label="Email"
								type="email"
								autocomplete="off"
								required
							/>
						{/snippet}
					</accountForm.AppField>
					<accountForm.AppField
						name="password"
						validators={{
							onSubmit: ({ value }) =>
								value ? undefined : 'Temporary password is required.'
						}}
					>
						{#snippet children(field)}
							<field.InputGroup id="create-password" label="Temporary password">
								<field.InputGroupInput
									id="create-password"
									type="password"
									autocomplete="new-password"
									required
								/>
								<InputGroup.Addon align="inline-end" class="gap-1 py-0">
									<InputGroup.Button
										size="icon-xs"
										class="text-foreground"
										onclick={() => {
											field.handleChange(generatePassword());
											copied = false;
											clearTimeout(copyTimer);
										}}
										aria-label="Generate temporary password"
									>
										<RefreshCwIcon />
									</InputGroup.Button>
									<InputGroup.Button
										size="icon-xs"
										class="text-foreground"
										onclick={() => copyPassword(field.state.value)}
										disabled={!field.state.value}
										aria-label={copied ? 'Copied' : 'Copy temporary password'}
									>
										{#if copied}
											<CheckIcon />
										{:else}
											<CopyIcon />
										{/if}
									</InputGroup.Button>
									<span class="sr-only" aria-live="polite">
										{copied ? 'Temporary password copied' : ''}
									</span>
								</InputGroup.Addon>
							</field.InputGroup>
						{/snippet}
					</accountForm.AppField>
					{#if targetRole === 'agent'}
						<accountForm.AppField
							name="whatsapp_number"
							validators={{
								onSubmit: ({ value }) =>
									value.trim() ? undefined : 'WhatsApp number is required.'
							}}
						>
							{#snippet children(field)}
								<field.Input
									id="create-whatsapp"
									label="WhatsApp number"
									placeholder="+919876543210"
									required
								/>
							{/snippet}
						</accountForm.AppField>
					{/if}
					<accountForm.Subscribe selector={(state) => state.errorMap.onServer}>
						{#snippet children(error)}
							{#if error}
								<Field.Error id="create-form-error" tabindex={-1}>{String(error)}</Field.Error>
							{/if}
						{/snippet}
					</accountForm.Subscribe>

					<Dialog.Footer class="-mx-4 -mb-4 mt-2">
						<Dialog.Close>
							{#snippet child({ props })}
								<Button variant="outline" {...props}>Cancel</Button>
							{/snippet}
						</Dialog.Close>
						<Button type="submit" disabled={submitting}>
							{submitting ? 'Creating…' : 'Create account'}
						</Button>
					</Dialog.Footer>
				</form>
			{/snippet}
		</accountForm.Subscribe>
	</Dialog.Content>
</Dialog.Root>
