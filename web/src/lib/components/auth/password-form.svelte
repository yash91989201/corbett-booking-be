<script lang="ts">
	import { goto } from '$app/navigation';
	import { onMount } from 'svelte';
	import { api, ApiError } from '#lib/api.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Field from '#lib/components/ui/field/index.js';
	import { createAppForm } from '#lib/components/ui/form/index.js';
	import {
		applyApiError,
		clearApiErrors,
		focusFirstInvalid,
		setFormError
	} from '#lib/form-errors.js';
	import { notifyFailure } from '#lib/notify.js';
	import { roleHome } from '#lib/roles.js';
	import { session } from '#lib/session.svelte.js';
	import type { CookieSession } from '#lib/types.js';
	import AuthCard from './auth-card.svelte';

	const order = ['email', 'password'] as const;
	let busy = false;
	const form = createAppForm(() => ({
		defaultValues: { email: '', password: '' },
		onSubmit: async ({ value }) => {
			try {
				const answer = await api.post<CookieSession>('/api/v1/auth/password', { body: value });
				session.signedIn();
				if (answer.user.must_change_password) {
					await goto('/auth/change-password');
					return;
				}
				await goto(roleHome(answer.user.role));
			} catch (cause) {
				if (cause instanceof ApiError && cause.status === 401) {
					setFormError(
						form,
						cause.code === 'temporary_password_expired'
							? cause.message
							: 'Invalid email or password'
					);
				} else if (cause instanceof ApiError && cause.status === 422) {
					await applyApiError(
						form,
						cause,
						order,
						'Please provide a valid email address and password',
						'password-form'
					);
				} else if (cause instanceof ApiError && cause.status >= 500) {
					setFormError(form, 'An error occurred. Please try again.');
				} else {
					notifyFailure(cause);
				}
				throw cause;
			}
		}
	}));

	onMount(() => document.querySelector<HTMLInputElement>('#password-form [name="email"]')?.focus());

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
		await focusFirstInvalid(form, order, 'password-form');
		busy = false;
	}
</script>

<AuthCard title="Sign in" description="Enter your staff email and password to continue">
	<Field.Group>
		<form.Subscribe selector={(state) => state.isSubmitting}>
			{#snippet children(submitting)}
				<form
					id="password-form"
					method="POST"
					novalidate
					onsubmit={submit}
					aria-busy={submitting || undefined}
					inert={submitting}
				>
					<Field.Group>
						<form.AppField
							name="email"
							validators={{
								onSubmit: ({ value }) =>
									value.trim() ? undefined : 'Email is required.'
							}}
						>
							{#snippet children(field)}
								<field.Input
									id="email"
									label="Email"
									type="email"
									placeholder="name@example.com"
									autocomplete="email"
								/>
							{/snippet}
						</form.AppField>
						<form.AppField
							name="password"
							validators={{
								onSubmit: ({ value }) =>
									value ? undefined : 'Password is required.'
							}}
						>
							{#snippet children(field)}
								<field.Input
									id="password"
									label="Password"
									type="password"
									placeholder="••••••••"
									autocomplete="current-password"
								/>
							{/snippet}
						</form.AppField>
						<form.Subscribe selector={(state) => state.errorMap.onServer}>
							{#snippet children(error)}
								{#if error}
									<Field.Error id="password-form-error" tabindex={-1}>
										{String(error)}
									</Field.Error>
								{/if}
							{/snippet}
						</form.Subscribe>
						<Button type="submit" class="w-full" disabled={submitting}>
							{submitting ? 'Signing in…' : 'Sign in'}
						</Button>
					</Field.Group>
				</form>
			{/snippet}
		</form.Subscribe>
	</Field.Group>
</AuthCard>
