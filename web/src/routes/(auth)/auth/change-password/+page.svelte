<script lang="ts">
	import { goto } from '$app/navigation';
	import { onMount, tick } from 'svelte';
	import { api, ApiError } from '#lib/api.js';
	import AuthCard from '#lib/components/auth/auth-card.svelte';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Field from '#lib/components/ui/field/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { notifyFailure } from '#lib/notify.js';
	import { roleHome } from '#lib/roles.js';
	import { session } from '#lib/session.svelte.js';
	import type { CookieSession } from '#lib/types.js';

	let currentPassword = $state('');
	let newPassword = $state('');
	let message = $state('');
	let pending = $state(false);
	let currentInput = $state<HTMLInputElement | null>(null);

	onMount(() => currentInput?.focus());

	async function fail(text: string) {
		message = text;
		pending = false;
		await tick();
		currentInput?.focus();
	}

	async function submit(event: SubmitEvent) {
		event.preventDefault();
		if (!currentPassword || !newPassword) {
			await fail('Enter the temporary password and a new password');
			return;
		}
		if (newPassword.length < 12) {
			await fail('The new password must contain at least 12 characters');
			return;
		}
		if (newPassword === currentPassword) {
			await fail('Choose a password that differs from the temporary password');
			return;
		}
		pending = true;
		try {
			await api.post<CookieSession>('/api/v1/account/password', {
				body: { current_password: currentPassword, new_password: newPassword }
			});
		} catch (cause) {
			if (cause instanceof ApiError && cause.status === 401) {
				await fail(cause.code === 'invalid_credentials' ? 'The temporary password is not correct' : cause.message);
				return;
			}
			if (cause instanceof ApiError && cause.status === 422) {
				await fail(cause.fields.new_password ?? cause.fields.current_password ?? cause.message);
				return;
			}
			if (cause instanceof ApiError && cause.status >= 500) {
				await fail('An error occurred. Please try again.');
				return;
			}
			pending = false;
			notifyFailure(cause);
			return;
		}
		session.signedIn();
		const account = await session.refresh();
		await goto(roleHome(account?.user.role ?? ''));
	}
</script>

<AuthCard
	title="Choose a password"
	description="Replace the temporary password before opening the app"
>
	<Field.Group>
		<form
			id="change-password-form"
			method="POST"
			onsubmit={submit}
			aria-busy={pending || undefined}
			inert={pending}
		>
			<Field.Group>
				<Field.Field>
					<Field.Label for="current-password">Temporary password</Field.Label>
					<Input
						bind:ref={currentInput}
						bind:value={currentPassword}
						id="current-password"
						name="current-password"
						type="password"
						autocomplete="current-password"
						aria-invalid={message ? 'true' : 'false'}
						aria-describedby={message ? 'change-password-error' : undefined}
					/>
				</Field.Field>
				<Field.Field>
					<Field.Label for="new-password">New password</Field.Label>
					<Input
						bind:value={newPassword}
						id="new-password"
						name="new-password"
						type="password"
						placeholder="At least 12 characters"
						autocomplete="new-password"
						aria-invalid={message ? 'true' : 'false'}
						aria-describedby={message ? 'change-password-error' : undefined}
					/>
					{#if message}
						<Field.Error id="change-password-error">{message}</Field.Error>
					{/if}
				</Field.Field>
				<Button type="submit" class="w-full">Save password</Button>
			</Field.Group>
		</form>
		<p class="text-center text-sm text-muted-foreground">
			Temporary passwords expire after 24 hours.
			<a href="/auth/password" class="underline underline-offset-4">Sign in again</a>
		</p>
	</Field.Group>
</AuthCard>
