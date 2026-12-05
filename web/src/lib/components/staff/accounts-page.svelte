<script lang="ts">
	import { createMutation, createQuery, useQueryClient } from '@tanstack/svelte-query';
	import {
		createTable,
		FlexRender,
		renderComponent,
		tableFeatures,
		type ColumnDef
	} from '@tanstack/svelte-table';
	import { createAppForm } from '#lib/components/ui/form/index.js';
	import { api, ApiError } from '#lib/api.js';
	import { applyApiError, clearApiErrors, focusFirstInvalid } from '#lib/form-errors.js';
	import { notifyError, notifyFailure, notifySuccess } from '#lib/notify.js';
	import { staffQueryKey } from '#lib/query.js';
	import { session } from '#lib/session.svelte.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Card from '#lib/components/ui/card/index.js';
	import * as Field from '#lib/components/ui/field/index.js';
	import * as Table from '#lib/components/ui/table/index.js';
	import type { List, StaffAccount, StaffAccountAnswer } from '#lib/types.js';
	import AccountEditor from './account-editor.svelte';
	import AccountRowActions from './account-row-actions.svelte';
	import PasswordBadge from './password-badge.svelte';

	let { targetRole }: { targetRole: 'admin' | 'agent' } = $props();

	const base = $derived(targetRole === 'admin' ? '/api/v1/admins' : '/api/v1/agents');
	const label = $derived(targetRole === 'admin' ? 'Admins' : 'Agents');
	const single = $derived(targetRole === 'admin' ? 'admin' : 'agent');

	const queryClient = useQueryClient();
	const accountId = $derived(session.account?.user.id ?? '');
	const queryKey = $derived(staffQueryKey(targetRole, accountId));

	const list = createQuery(() => ({
		queryKey,
		queryFn: ({ signal }) => api.get<List<StaffAccount>>(base, { signal }),
		enabled: accountId !== ''
	}));

	// A denied or expired list request rechecks the session instead of leaving
	// protected rows under a stale identity.
	$effect(() => {
		const error = list.error;
		if (error instanceof ApiError && (error.status === 401 || error.status === 403)) {
			session.refresh().catch(() => {
				// The next load reports the failure.
			});
		}
	});

	const accounts = $derived(list.data?.items ?? []);
	let selectedId = $state<string | null>(null);
	let creating = false;
	const selected = $derived(accounts.find((account) => account.id === selectedId) ?? null);

	const features = tableFeatures({});
	const columns = $derived.by<ColumnDef<typeof features, StaffAccount>[]>(() => {
		const items: ColumnDef<typeof features, StaffAccount>[] = [
			{ accessorKey: 'name', header: 'Name' },
			{ accessorKey: 'email', header: 'Email' }
		];
		if (targetRole === 'agent') {
			items.push({
				accessorKey: 'whatsapp_number',
				header: 'WhatsApp',
				cell: (info) => info.getValue() ?? '—'
			});
		}
		items.push(
			{
				accessorKey: 'must_change_password',
				header: 'Password',
				cell: (info) => renderComponent(PasswordBadge, { temporary: Boolean(info.getValue()) })
			},
			{
				id: 'actions',
				header: 'Actions',
				cell: (info) =>
					renderComponent(AccountRowActions, {
						account: info.row.original,
						disabled: deleteAccount.isPending,
						onEdit: (account) => {
							selectedId = account.id;
						},
						onDelete: askDelete
					})
			}
		);
		return items;
	});

	const table = createTable({
		features,
		get columns() {
			return columns;
		},
		get data() {
			return accounts;
		}
	});

	const createOrder = ['name', 'email', 'password', 'whatsapp_number'] as const;
	const accountForm = createAppForm(() => ({
		defaultValues: { name: '', email: '', password: '', whatsapp_number: '' },
		onSubmit: async ({ value }) => {
			try {
				const answer = await api.post<StaffAccountAnswer>(base, { body: value });
				notifySuccess('Account created', 'The temporary password expires in 24 hours.');
				accountForm.reset();
				selectedId = answer.account.id;
				await queryClient.invalidateQueries({ queryKey });
			} catch (cause) {
				await applyApiError(accountForm, cause, createOrder, 'Account could not be created', 'create-form');
				throw cause;
			}
		}
	}));

	const deleteAccount = createMutation(() => ({
		mutationFn: (account: StaffAccount) =>
			api.delete(`${base}/${encodeURIComponent(account.id)}`),
		onSuccess: async (_data, account) => {
			notifySuccess('Account deleted', 'The account and its sessions are gone.');
			if (selectedId === account.id) {
				selectedId = null;
			}
			await queryClient.invalidateQueries({ queryKey });
		},
		onError: (cause) => report(cause, 'Account could not be deleted')
	}));

	async function submitCreate(event: SubmitEvent) {
		event.preventDefault();
		if (creating) {
			return;
		}
		creating = true;
		clearApiErrors(accountForm, createOrder);
		try {
			await accountForm.handleSubmit();
		} catch {
			// The error is displayed beside its field or on the form.
		}
		await focusFirstInvalid(accountForm, createOrder, 'create-form');
		creating = false;
	}

	function askDelete(account: StaffAccount) {
		if (deleteAccount.isPending) {
			return;
		}
		if (!confirm(`Permanently delete ${account.name} (${account.email})?`)) {
			return;
		}
		deleteAccount.mutate(account);
	}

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
</script>

<div class="space-y-6">
	<div>
		<h1 class="text-3xl font-bold tracking-tight">{label}</h1>
		<p class="mt-2 text-muted-foreground">
			Create and manage {label.toLowerCase()}. Temporary passwords expire after 24 hours.
		</p>
	</div>

	<Card.Root>
		<Card.Header>
			<Card.Title>New {single}</Card.Title>
			<Card.Description>The new account must choose a permanent password at sign-in.</Card.Description>
		</Card.Header>
		<Card.Content>
			<accountForm.Subscribe selector={(state) => state.isSubmitting}>
				{#snippet children(submitting)}
					<form
						id="create-form"
						class="grid gap-4 sm:grid-cols-2"
						novalidate
						onsubmit={submitCreate}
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
								<field.Input
									id="create-name"
									label="Name"
									autocomplete="off"
									required
								/>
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
								<field.Input
									id="create-password"
									label="Temporary password"
									type="password"
									autocomplete="new-password"
									required
								/>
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
									<div class="sm:col-span-2">
										<Field.Error id="create-form-error" tabindex={-1}>{String(error)}</Field.Error>
									</div>
								{/if}
							{/snippet}
						</accountForm.Subscribe>
						<div class="sm:col-span-2">
							<Button type="submit" disabled={submitting}>
								{submitting ? 'Creating…' : 'Create account'}
							</Button>
						</div>
					</form>
				{/snippet}
			</accountForm.Subscribe>
		</Card.Content>
	</Card.Root>

	<Card.Root>
		<Card.Header>
			<Card.Title>{label}</Card.Title>
			<Card.Description>All {label.toLowerCase()} are shared across managers.</Card.Description>
		</Card.Header>
		<Card.Content>
			{#if list.isLoading}
				<p class="text-sm text-muted-foreground">Loading…</p>
			{:else if list.isError && !list.data}
				<div class="flex flex-col items-start gap-3">
					<p class="text-sm text-destructive">
						{list.error instanceof Error ? list.error.message : 'Accounts could not be loaded'}
					</p>
					<Button
						variant="outline"
						size="sm"
						onclick={() => list.refetch()}
						disabled={list.isFetching}
					>
						{list.isFetching ? 'Retrying…' : 'Retry'}
					</Button>
				</div>
			{:else if list.data}
				{#if list.isError}
					<div class="mb-4 flex flex-wrap items-center justify-between gap-3">
						<p class="text-sm text-destructive">The list could not be refreshed.</p>
						<Button
							variant="outline"
							size="sm"
							onclick={() => list.refetch()}
							disabled={list.isFetching}
						>
							{list.isFetching ? 'Retrying…' : 'Retry'}
						</Button>
					</div>
				{/if}
				{#if accounts.length === 0}
					<p class="text-sm text-muted-foreground">No {label.toLowerCase()} yet.</p>
				{:else}
					<div class="overflow-x-auto rounded-lg border">
						<Table.Root>
							<Table.Header>
								{#each table.getHeaderGroups() as headerGroup (headerGroup.id)}
									<Table.Row>
										{#each headerGroup.headers as header (header.id)}
											{#if !header.isPlaceholder}
												<Table.Head
													class={header.column.id === 'actions' ? 'text-right' : undefined}
												>
													<FlexRender {header} />
												</Table.Head>
											{/if}
										{/each}
									</Table.Row>
								{/each}
							</Table.Header>
							<Table.Body>
								{#each table.getRowModel().rows as row (row.id)}
									<Table.Row>
										{#each row.getAllCells() as cell (cell.id)}
											<Table.Cell
												class={cell.column.id === 'actions' ? 'text-right' : undefined}
											>
												<FlexRender {cell} />
											</Table.Cell>
										{/each}
									</Table.Row>
								{/each}
							</Table.Body>
						</Table.Root>
					</div>
				{/if}
			{/if}
		</Card.Content>
	</Card.Root>

	{#if selected}
		{#key selected.id}
			<AccountEditor
				account={selected}
				{base}
				{targetRole}
				{queryKey}
				deleting={deleteAccount.isPending}
				onDelete={askDelete}
			/>
		{/key}
	{/if}
</div>
