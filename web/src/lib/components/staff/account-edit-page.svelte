<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { createMutation, createQuery, useQueryClient } from '@tanstack/svelte-query';
	import { api, ApiError } from '#lib/api.js';
	import { notifyError, notifyFailure, notifySuccess } from '#lib/notify.js';
	import { staffQueryKey } from '#lib/query.js';
	import { session } from '#lib/session.svelte.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as AlertDialog from '#lib/components/ui/alert-dialog/index.js';
	import * as Card from '#lib/components/ui/card/index.js';
	import type { StaffAccount, StaffAccountAnswer } from '#lib/types.js';
	import AccountEditor from './account-editor.svelte';
	import PasswordBadge from './password-badge.svelte';

	let { targetRole }: { targetRole: 'admin' | 'agent' } = $props();

	const base = $derived(targetRole === 'admin' ? '/api/v1/admins' : '/api/v1/agents');
	const label = $derived(targetRole === 'admin' ? 'Admins' : 'Agents');
	const single = $derived(targetRole === 'admin' ? 'admin' : 'agent');
	const tableHref = $derived(targetRole === 'admin' ? '/platform' : '/console');

	const queryClient = useQueryClient();
	const accountId = $derived(session.account?.user.id ?? '');
	const id = $derived(page.params.id ?? '');
	const queryKey = $derived(staffQueryKey(targetRole, accountId));
	const detailKey = $derived(['staff-account', targetRole, accountId, id] as const);

	const accountQuery = createQuery(() => ({
		queryKey: detailKey,
		queryFn: ({ signal }) =>
			api.get<StaffAccountAnswer>(`${base}/${encodeURIComponent(id)}`, { signal }),
		enabled: accountId !== '' && id !== ''
	}));
	const account = $derived(accountQuery.data?.account ?? null);
	const missing = $derived(
		accountQuery.error instanceof ApiError && accountQuery.error.status === 404
	);
	const denied = $derived(
		accountQuery.error instanceof ApiError &&
			(accountQuery.error.status === 401 || accountQuery.error.status === 403)
	);

	// A denied or expired request rechecks the session instead of leaving a
	// cached editor under a stale identity.
	$effect(() => {
		const error = accountQuery.error;
		if (error instanceof ApiError && (error.status === 401 || error.status === 403)) {
			session.refresh().catch(() => {
				// The next load reports the failure.
			});
		}
	});

	let deleteOpen = $state(false);

	const deleteAccount = createMutation(() => ({
		mutationFn: () => api.delete(`${base}/${encodeURIComponent(id)}`),
		onSuccess: async () => {
			deleteOpen = false;
			queryClient.removeQueries({ queryKey: detailKey });
			await queryClient.invalidateQueries({ queryKey }).catch(() => {});
			notifySuccess('Account deleted', 'The account and its sessions are gone.');
			await goto(tableHref);
		},
		onError: (cause) => {
			deleteOpen = false;
			report(cause, 'Account could not be deleted');
		}
	}));

	function report(cause: unknown, fallback: string) {
		if (cause instanceof ApiError && cause.status === 422) {
			notifyError('Check the fields', Object.values(cause.fields)[0] ?? cause.message);
			return;
		}
		if (
			cause instanceof ApiError &&
			(cause.status === 400 ||
				cause.status === 401 ||
				cause.status === 403 ||
				cause.status === 404 ||
				cause.status === 409)
		) {
			notifyError(fallback, cause.message);
			return;
		}
		notifyFailure(cause, 'Request failed', fallback);
	}

	function askDelete(_account: StaffAccount) {
		if (!deleteAccount.isPending) {
			deleteOpen = true;
		}
	}
</script>

<div class="space-y-6">
	<div class="min-w-0">
		<Button variant="ghost" size="sm" href={tableHref} class="-ml-2">← Back to {label}</Button>
		<h1 class="mt-2 text-3xl font-bold tracking-tight">Edit {single}</h1>
		{#if account}
			<p class="mt-2 flex flex-wrap items-center gap-2 text-muted-foreground">
				<span>{account.name} · {account.email}</span>
				<PasswordBadge temporary={account.must_change_password} />
			</p>
		{/if}
	</div>

	<Card.Root>
		<Card.Content>
			{#if accountQuery.isLoading}
				<p class="text-sm text-muted-foreground">Loading…</p>
			{:else if accountQuery.isError && (missing || denied || !account)}
				<div class="flex flex-col items-start gap-3">
					<p class="text-sm text-destructive">
						{missing
							? `This ${single} no longer exists.`
							: accountQuery.error instanceof Error
								? accountQuery.error.message
								: `The ${single} could not be loaded`}
					</p>
					<div class="flex flex-wrap items-center gap-2">
						{#if !missing}
							<Button
								variant="outline"
								onclick={() => accountQuery.refetch()}
								disabled={accountQuery.isFetching}
							>
								{accountQuery.isFetching ? 'Retrying…' : 'Retry'}
							</Button>
						{/if}
						<Button variant="outline" href={tableHref}>Back to {label.toLowerCase()}</Button>
					</div>
				</div>
			{:else if account}
				<AccountEditor
					{account}
					{base}
					{targetRole}
					{queryKey}
					detailQueryKey={detailKey}
					deleting={deleteAccount.isPending}
					onDelete={askDelete}
				/>
			{/if}
		</Card.Content>
	</Card.Root>
</div>

<AlertDialog.Root bind:open={deleteOpen}>
	<AlertDialog.Content>
		<AlertDialog.Header>
			<AlertDialog.Title>Delete {account?.name}?</AlertDialog.Title>
			<AlertDialog.Description>
				{account?.email} and all its sessions will be removed. This cannot be undone.
			</AlertDialog.Description>
		</AlertDialog.Header>
		<AlertDialog.Footer>
			<AlertDialog.Cancel>Cancel</AlertDialog.Cancel>
			<AlertDialog.Action
				variant="destructive"
				onclick={() => deleteAccount.mutate()}
				disabled={deleteAccount.isPending}
			>
				{deleteAccount.isPending ? 'Deleting…' : 'Delete'}
			</AlertDialog.Action>
		</AlertDialog.Footer>
	</AlertDialog.Content>
</AlertDialog.Root>
