<script lang="ts">
	import { goto } from '$app/navigation';
	import { onMount } from 'svelte';
	import { api, ApiError } from '#lib/api.js';
	import AuthCard from '#lib/components/auth/auth-card.svelte';
	import { createAppForm } from '#lib/components/ui/form/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Field from '#lib/components/ui/field/index.js';
	import {
		applyApiError,
		clearApiErrors,
		focusFirstInvalid,
		setFieldError,
		setFormError
	} from '#lib/form-errors.js';
	import { notifyFailure } from '#lib/notify.js';
	import { roleHome } from '#lib/roles.js';
	import { session } from '#lib/session.svelte.js';
	import type { CookieSession } from '#lib/types.js';

	const order = ['current_password', 'new_password'] as const;
	let busy = false;
	const form = createAppForm(() => ({
		defaultValues: { current_password: '', new_password: '' },
		validators: {
			onSubmit: ({ value }) => {
				if (
					value.current_password &&
					value.new_password &&
					value.new_password === value.current_password
				) {
					return {
						fields: {
							new_password: 'Choose a password that differs from the temporary password'
						}
					};
				}
			}
		},
		onSubmit: async ({ value }) => {
			try {
				await api.post<CookieSession>('/api/v1/account/password', { body: value });
			} catch (cause) {
				if (cause instanceof ApiError && cause.status === 401) {
					setFieldError(
						form,
						'current_password',
						cause.code === 'invalid_credentials'
							? 'The temporary password is not correct'
							: cause.message
					);
				} else if (cause instanceof ApiError && cause.status === 422) {
					await applyApiError(
						form,
						cause,
						order,
						'Enter the temporary password and a new password',
						'change-password-form'
					);
				} else if (cause instanceof ApiError && cause.status >= 500) {
					setFormError(form, 'An error occurred. Please try again.');
				} else {
					notifyFailure(cause);
				}
				throw cause;
			}
			session.signedIn();
			const account = await session.refresh();
			await goto(roleHome(account?.user.role ?? ''));
		}
	}));

	onMount(() =>
		document.querySelector<HTMLInputElement>('#change-password-form [name="current_password"]')?.focus()
	);

	async function submit(event: SubmitEvent) {
		event.preventDefault();
		if (busy) {
			return;
		}
		busy = true;
		clearApiErrors(form, order);
		try {
			await form.handleSubmit();
		} catch {
			// The error is displayed beside its field or on the form.
		}
		await focusFirstInvalid(form, order, 'change-password-form');
		busy = false;
	}
</script>

<AuthCard
	title="Choose a password"
	description="Replace the temporary password before opening the app"
>
	<Field.Group>
		<form.Subscribe selector={(state) => state.isSubmitting}>
			{#snippet children(submitting)}
				<form
					id="change-password-form"
					method="POST"
					novalidate
					onsubmit={submit}
					aria-busy={submitting || undefined}
					inert={submitting}
				>
					<Field.Group>
						<form.AppField
							name="current_password"
							validators={{
								onSubmit: ({ value }) =>
									value ? undefined : 'Temporary password is required.'
							}}
						>
							{#snippet children(field)}
								<field.Input
									id="current-password"
									label="Temporary password"
									type="password"
									autocomplete="current-password"
								/>
							{/snippet}
						</form.AppField>
						<form.AppField
							name="new_password"
							validators={{
								onSubmit: ({ value }) => {
									if (!value) {
										return 'New password is required.';
									}
									if (value.length < 12) {
										return 'The new password must contain at least 12 characters';
									}
								}
							}}
						>
							{#snippet children(field)}
								<field.Input
									id="new-password"
									label="New password"
									type="password"
									placeholder="At least 12 characters"
									autocomplete="new-password"
								/>
							{/snippet}
						</form.AppField>
						<form.Subscribe selector={(state) => state.errorMap.onServer}>
							{#snippet children(error)}
								{#if error}
									<Field.Error id="change-password-error" tabindex={-1}>
										{String(error)}
									</Field.Error>
								{/if}
							{/snippet}
						</form.Subscribe>
						<Button type="submit" class="w-full" disabled={submitting}>
							{submitting ? 'Saving…' : 'Save password'}
						</Button>
					</Field.Group>
				</form>
			{/snippet}
		</form.Subscribe>
		<p class="text-center text-sm text-muted-foreground">
			Temporary passwords expire after 24 hours.
			<a href="/auth/password" class="underline underline-offset-4">Sign in again</a>
		</p>
	</Field.Group>
</AuthCard>
