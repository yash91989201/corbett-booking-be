<script lang="ts">
	import { onDestroy } from 'svelte';
	import { createMutation, useQueryClient } from '@tanstack/svelte-query';
	import { type AnyFormApi } from '@tanstack/svelte-form';
	import CheckIcon from '@lucide/svelte/icons/check';
	import CopyIcon from '@lucide/svelte/icons/copy';
	import RefreshCwIcon from '@lucide/svelte/icons/refresh-cw';
	import { api, ApiError } from '#lib/api.js';
	import { createAppForm } from '#lib/components/ui/form/index.js';
	import { applyApiError, clearApiErrors, focusFirstInvalid } from '#lib/form-errors.js';
	import { notifySuccess } from '#lib/notify.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Field from '#lib/components/ui/field/index.js';
	import * as InputGroup from '#lib/components/ui/input-group/index.js';
	import * as Item from '#lib/components/ui/item/index.js';
	import * as Tabs from '#lib/components/ui/tabs/index.js';
	import type { StaffAccount, StaffAccountAnswer } from '#lib/types.js';

	let {
		account,
		base,
		targetRole,
		queryKey,
		detailQueryKey,
		deleting,
		onDelete
	}: {
		account: StaffAccount;
		base: string;
		targetRole: 'admin' | 'agent';
		queryKey: readonly unknown[];
		detailQueryKey?: readonly unknown[];
		deleting: boolean;
		onDelete: (account: StaffAccount) => void;
	} = $props();

	const queryClient = useQueryClient();
	const invalidate = () =>
		Promise.all(
			[queryKey, detailQueryKey]
				.filter((key): key is readonly unknown[] => key !== undefined)
				.map((key) => queryClient.invalidateQueries({ queryKey: key }))
		);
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
			await invalidate();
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
				await invalidate();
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
				await invalidate();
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

	function resetProfile() {
		clearApiErrors(profileForm, profileOrder);
		profileForm.reset();
		profileForm.setFieldValue('name', account.name);
		profileForm.setFieldValue('whatsapp_number', account.whatsapp_number ?? '');
	}

	function resetEmail() {
		clearApiErrors(emailForm, emailOrder);
		emailForm.reset();
		emailForm.setFieldValue('email', account.email);
		emailForm.setFieldValue('password', '');
	}

	function resetPassword() {
		clearApiErrors(passwordForm, passwordOrder);
		passwordForm.reset();
	}

	// 18 bytes encode to 24 URL-safe base64 characters without padding.
	function generatePassword(): string {
		const bytes = crypto.getRandomValues(new Uint8Array(18));
		let binary = '';
		for (const byte of bytes) {
			binary += String.fromCharCode(byte);
		}
		return btoa(binary).replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/, '');
	}

	let copiedField = $state<'email' | 'password' | null>(null);
	let copyTimer: ReturnType<typeof setTimeout> | undefined;

	function copyPassword(value: string, field: 'email' | 'password') {
		if (!value) {
			return;
		}
		navigator.clipboard
			.writeText(value)
			.then(() => {
				copiedField = field;
				clearTimeout(copyTimer);
				copyTimer = setTimeout(() => (copiedField = null), 2000);
			})
			.catch(() => {});
	}

	let wide = $state(false);

	$effect(() => {
		const media = window.matchMedia('(min-width: 1024px)');
		wide = media.matches;
		const update = (event: MediaQueryListEvent) => (wide = event.matches);
		media.addEventListener('change', update);
		return () => media.removeEventListener('change', update);
	});

	onDestroy(() => clearTimeout(copyTimer));
</script>

<div class="space-y-6">
	<Tabs.Root value="profile" orientation={wide ? 'vertical' : 'horizontal'} class="gap-4 lg:gap-8">
		<Tabs.List class="w-full lg:w-40">
			<Tabs.Trigger value="profile">Profile</Tabs.Trigger>
			<Tabs.Trigger value="email">Login email</Tabs.Trigger>
			<Tabs.Trigger value="password">Password</Tabs.Trigger>
		</Tabs.List>

		<div class="min-w-0 flex-1 space-y-5">
			<Tabs.Content value="profile" class="space-y-4">
				<p class="text-sm text-muted-foreground">Shown to everyone in the staff app.</p>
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
							<profileForm.AppField
								name="name"
								validators={{
									onSubmit: ({ value }) => (value.trim() ? undefined : 'Name is required.')
								}}
							>
								{#snippet children(field)}
									<field.Input id="profile-name" label="Name" autocomplete="off" required />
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
										<Field.Error id="profile-form-error" tabindex={-1}
											>{String(error)}</Field.Error
										>
									{/if}
								{/snippet}
							</profileForm.Subscribe>
							<div class="flex justify-end gap-2">
								<Button type="button" variant="outline" onclick={resetProfile} disabled={submitting}>
									Reset
								</Button>
								<Button type="submit" disabled={submitting}>
									{submitting ? 'Saving…' : 'Save profile'}
								</Button>
							</div>
						</form>
					{/snippet}
				</profileForm.Subscribe>
			</Tabs.Content>

			<Tabs.Content value="email" class="space-y-4">
				<p class="text-sm text-muted-foreground">
					Changing the email also replaces the password and signs the account out everywhere.
				</p>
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
							<emailForm.AppField
								name="email"
								validators={{
									onSubmit: ({ value }) =>
										value.trim() ? undefined : 'New email is required.'
								}}
							>
								{#snippet children(field)}
									<field.Input id="login-email" label="New email" type="email" required />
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
									<field.InputGroup id="login-email-password" label="New temporary password">
										<field.InputGroupInput
											id="login-email-password"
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
													copiedField = null;
													clearTimeout(copyTimer);
												}}
												aria-label="Generate new temporary password"
											>
												<RefreshCwIcon />
											</InputGroup.Button>
											<InputGroup.Button
												size="icon-xs"
												class="text-foreground"
												onclick={() => copyPassword(field.state.value, 'email')}
												disabled={!field.state.value}
												aria-label="Copy new temporary password"
											>
												{#if copiedField === 'email'}
													<CheckIcon />
												{:else}
													<CopyIcon />
												{/if}
											</InputGroup.Button>
											<span class="sr-only" aria-live="polite">
												{copiedField === 'email' ? 'New temporary password copied' : ''}
											</span>
										</InputGroup.Addon>
									</field.InputGroup>
								{/snippet}
							</emailForm.AppField>
							<emailForm.Subscribe selector={(state) => state.errorMap.onServer}>
								{#snippet children(error)}
									{#if error}
										<Field.Error id="email-form-error" tabindex={-1}>{String(error)}</Field.Error>
									{/if}
								{/snippet}
							</emailForm.Subscribe>
							<div class="flex justify-end gap-2">
								<Button type="button" variant="outline" onclick={resetEmail} disabled={submitting}>
									Reset
								</Button>
								<Button type="submit" disabled={submitting}>
									{submitting ? 'Changing…' : 'Change email'}
								</Button>
							</div>
						</form>
					{/snippet}
				</emailForm.Subscribe>
			</Tabs.Content>

			<Tabs.Content value="password" class="space-y-4">
				<p class="text-sm text-muted-foreground">
					Prior sessions stop working. The password expires in 24 hours.
				</p>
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
							<passwordForm.AppField
								name="password"
								validators={{
									onSubmit: ({ value }) =>
										value ? undefined : 'Temporary password is required.'
								}}
							>
								{#snippet children(field)}
									<field.InputGroup id="reset-password" label="Temporary password">
										<field.InputGroupInput
											id="reset-password"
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
													copiedField = null;
													clearTimeout(copyTimer);
												}}
												aria-label="Generate temporary password"
											>
												<RefreshCwIcon />
											</InputGroup.Button>
											<InputGroup.Button
												size="icon-xs"
												class="text-foreground"
												onclick={() => copyPassword(field.state.value, 'password')}
												disabled={!field.state.value}
												aria-label="Copy temporary password"
											>
												{#if copiedField === 'password'}
													<CheckIcon />
												{:else}
													<CopyIcon />
												{/if}
											</InputGroup.Button>
											<span class="sr-only" aria-live="polite">
												{copiedField === 'password' ? 'Temporary password copied' : ''}
											</span>
										</InputGroup.Addon>
									</field.InputGroup>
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
							<div class="flex justify-end gap-2">
								<Button type="button" variant="outline" onclick={resetPassword} disabled={submitting}>
									Reset
								</Button>
								<Button type="submit" disabled={submitting}>
									{submitting ? 'Issuing…' : 'Issue temporary password'}
								</Button>
							</div>
						</form>
					{/snippet}
				</passwordForm.Subscribe>
			</Tabs.Content>

			<Item.Root
				variant="outline"
				class="flex-col items-stretch gap-3 border-destructive/40 bg-destructive/5 sm:flex-row sm:items-center"
			>
				<Item.Content>
					<Item.Title>Delete account</Item.Title>
					<Item.Description class="line-clamp-none">
						Credentials and sessions are removed permanently.
					</Item.Description>
				</Item.Content>
				<Item.Actions class="sm:ml-auto">
					<Button
						variant="destructive"
						class="w-full sm:w-auto"
						onclick={() => onDelete(account)}
						disabled={deleting}
					>
						Delete account
					</Button>
				</Item.Actions>
			</Item.Root>
		</div>
	</Tabs.Root>
</div>
