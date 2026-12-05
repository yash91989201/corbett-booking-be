<script lang="ts">
	import { createMutation, useQueryClient } from '@tanstack/svelte-query';
	import { type AnyFormApi } from '@tanstack/svelte-form';
	import { api, ApiError } from '#lib/api.js';
	import { createAppForm } from '#lib/components/ui/form/index.js';
	import { applyApiError, clearApiErrors, focusFirstInvalid } from '#lib/form-errors.js';
	import { notifySuccess } from '#lib/notify.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Card from '#lib/components/ui/card/index.js';
	import * as Field from '#lib/components/ui/field/index.js';
	import type { StaffAccount, StaffAccountAnswer } from '#lib/types.js';

	let {
		account,
		base,
		targetRole,
		queryKey,
		deleting,
		onDelete
	}: {
		account: StaffAccount;
		base: string;
		targetRole: 'admin' | 'agent';
		queryKey: readonly unknown[];
		deleting: boolean;
		onDelete: (account: StaffAccount) => void;
	} = $props();

	const queryClient = useQueryClient();
	const profileOrder = ['name', 'whatsapp_number'] as const;
	const emailOrder = ['email', 'password'] as const;
	const passwordOrder = ['password'] as const;

	const saveProfile = createMutation(() => ({
		mutationFn: (values: { name: string; whatsapp_number: string }) =>
			api.patch<StaffAccountAnswer>(`${base}/${encodeURIComponent(account.id)}`, {
				body: values
			}),
		onSuccess: async () => {
			notifySuccess('Account updated', 'The profile changes are saved.');
			await queryClient.invalidateQueries({ queryKey });
		}
	}));

	const profileForm = createAppForm(() => ({
		defaultValues: {
			name: account.name,
			whatsapp_number: account.whatsapp_number ?? ''
		},
		onSubmit: async ({ value }) => {
			try {
				await saveProfile.mutateAsync({
					name: value.name,
					whatsapp_number: value.whatsapp_number
				});
			} catch (cause) {
				await applyApiError(
					profileForm,
					cause,
					profileOrder,
					'Account could not be updated',
					'profile-form'
				);
				throw cause;
			}
		}
	}));

	const emailForm = createAppForm(() => ({
		defaultValues: { email: account.email, password: '' },
		onSubmit: async ({ value }) => {
			try {
				await api.patch<StaffAccountAnswer>(`${base}/${encodeURIComponent(account.id)}`, {
					body: { email: value.email, password: value.password }
				});
				notifySuccess('Login email changed', 'Prior sessions and passwords no longer work.');
				emailForm.setFieldValue('password', '');
				await queryClient.invalidateQueries({ queryKey });
			} catch (cause) {
				await applyApiError(
					emailForm,
					cause,
					emailOrder,
					'Login email could not be changed',
					'email-form'
				);
				throw cause;
			}
		}
	}));

	const passwordForm = createAppForm(() => ({
		defaultValues: { password: '' },
		onSubmit: async ({ value }) => {
			try {
				await api.post(`${base}/${encodeURIComponent(account.id)}/temporary-password`, {
					body: { password: value.password }
				});
				notifySuccess(
					'Temporary password set',
					'Prior sessions no longer work. It expires in 24 hours.'
				);
				passwordForm.reset();
				await queryClient.invalidateQueries({ queryKey });
			} catch (cause) {
				await applyApiError(
					passwordForm,
					cause,
					passwordOrder,
					'Password could not be reset',
					'reset-password-form'
				);
				throw cause;
			}
		}
	}));

	const busy = new WeakSet<AnyFormApi>();

	async function submit(form: AnyFormApi, order: readonly string[], formId: string) {
		if (busy.has(form)) {
			return;
		}
		busy.add(form);
		clearApiErrors(form, order);
		try {
			await form.handleSubmit();
		} catch {
			// The error is displayed beside its field or on the form.
		}
		await focusFirstInvalid(form, order, formId);
		busy.delete(form);
	}
</script>

<Card.Root>
	<Card.Header>
		<Card.Title>{account.name}</Card.Title>
		<Card.Description>{account.email}</Card.Description>
	</Card.Header>
	<Card.Content class="grid gap-8 lg:grid-cols-2">
		<profileForm.Subscribe selector={(state) => state.isSubmitting}>
			{#snippet children(submitting)}
				<form
					id="profile-form"
					class="space-y-4"
					novalidate
					onsubmit={(event) => {
						event.preventDefault();
						submit(profileForm, profileOrder, 'profile-form');
					}}
					aria-busy={submitting || undefined}
					inert={submitting}
				>
					<h2 class="font-medium">Profile</h2>
					<profileForm.AppField
						name="name"
						validators={{
							onSubmit: ({ value }) => (value.trim() ? undefined : 'Name is required.')
						}}
					>
						{#snippet children(field)}
							<field.Input id="profile-name" label="Name" required />
						{/snippet}
					</profileForm.AppField>
					{#if targetRole === 'agent'}
						<profileForm.AppField
							name="whatsapp_number"
							validators={{
								onSubmit: ({ value }) =>
									value.trim() ? undefined : 'WhatsApp number is required.'
							}}
						>
							{#snippet children(field)}
								<field.Input id="profile-whatsapp" label="WhatsApp number" required />
							{/snippet}
						</profileForm.AppField>
					{/if}
					<profileForm.Subscribe selector={(state) => state.errorMap.onServer}>
						{#snippet children(error)}
							{#if error}
								<Field.Error id="profile-form-error" tabindex={-1}>{String(error)}</Field.Error>
							{/if}
						{/snippet}
					</profileForm.Subscribe>
					<Button type="submit" disabled={submitting}>
						{submitting ? 'Saving…' : 'Save profile'}
					</Button>
				</form>
			{/snippet}
		</profileForm.Subscribe>

		<emailForm.Subscribe selector={(state) => state.isSubmitting}>
			{#snippet children(submitting)}
				<form
					id="email-form"
					class="space-y-4"
					novalidate
					onsubmit={(event) => {
						event.preventDefault();
						submit(emailForm, emailOrder, 'email-form');
					}}
					aria-busy={submitting || undefined}
					inert={submitting}
				>
					<h2 class="font-medium">Login email</h2>
					<p class="text-sm text-muted-foreground">
						Changing the email also replaces the password and signs the account out everywhere.
					</p>
					<emailForm.AppField
						name="email"
						validators={{
							onSubmit: ({ value }) => (value.trim() ? undefined : 'New email is required.')
						}}
					>
						{#snippet children(field)}
							<field.Input
								id="login-email"
								label="New email"
								type="email"
								required
							/>
						{/snippet}
					</emailForm.AppField>
					<emailForm.AppField
						name="password"
						validators={{
							onSubmit: ({ value }) =>
								value ? undefined : 'New temporary password is required.'
						}}
					>
						{#snippet children(field)}
							<field.Input
								id="login-email-password"
								label="New temporary password"
								type="password"
								autocomplete="new-password"
								required
							/>
						{/snippet}
					</emailForm.AppField>
					<emailForm.Subscribe selector={(state) => state.errorMap.onServer}>
						{#snippet children(error)}
							{#if error}
								<Field.Error id="email-form-error" tabindex={-1}>{String(error)}</Field.Error>
							{/if}
						{/snippet}
					</emailForm.Subscribe>
					<Button type="submit" disabled={submitting}>
						{submitting ? 'Changing…' : 'Change email'}
					</Button>
				</form>
			{/snippet}
		</emailForm.Subscribe>

		<passwordForm.Subscribe selector={(state) => state.isSubmitting}>
			{#snippet children(submitting)}
				<form
					id="reset-password-form"
					class="space-y-4"
					novalidate
					onsubmit={(event) => {
						event.preventDefault();
						submit(passwordForm, passwordOrder, 'reset-password-form');
					}}
					aria-busy={submitting || undefined}
					inert={submitting}
				>
					<h2 class="font-medium">Reset password</h2>
					<passwordForm.AppField
						name="password"
						validators={{
							onSubmit: ({ value }) =>
								value ? undefined : 'Temporary password is required.'
						}}
					>
						{#snippet children(field)}
							<field.Input
								id="reset-password"
								label="Temporary password"
								type="password"
								autocomplete="new-password"
								required
							/>
						{/snippet}
					</passwordForm.AppField>
					<passwordForm.Subscribe selector={(state) => state.errorMap.onServer}>
						{#snippet children(error)}
							{#if error}
								<Field.Error id="reset-password-form-error" tabindex={-1}>
									{String(error)}
								</Field.Error>
							{/if}
						{/snippet}
					</passwordForm.Subscribe>
					<Button type="submit" disabled={submitting}>
						{submitting ? 'Issuing…' : 'Issue temporary password'}
					</Button>
				</form>
			{/snippet}
		</passwordForm.Subscribe>

		<div class="space-y-4">
			<h2 class="font-medium">Delete account</h2>
			<p class="text-sm text-muted-foreground">Permanent. Credentials and sessions are removed.</p>
			<Button variant="destructive" onclick={() => onDelete(account)} disabled={deleting}>
				Delete account
			</Button>
		</div>
	</Card.Content>
</Card.Root>
