<script lang="ts">
	import { createMutation, createQuery, useQueryClient } from '@tanstack/svelte-query';
	import {
		createPaginatedRowModel,
		createTable,
		FlexRender,
		renderComponent,
		rowPaginationFeature,
		tableFeatures,
		type ColumnDef
	} from '@tanstack/svelte-table';
	import Trash2Icon from '@lucide/svelte/icons/trash-2';
	import UsersIcon from '@lucide/svelte/icons/users';
	import { api, ApiError } from '#lib/api.js';
	import { notifyError, notifyFailure, notifySuccess } from '#lib/notify.js';
	import { staffQueryKey } from '#lib/query.js';
	import { session } from '#lib/session.svelte.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as AlertDialog from '#lib/components/ui/alert-dialog/index.js';
	import * as Card from '#lib/components/ui/card/index.js';
	import * as Dialog from '#lib/components/ui/dialog/index.js';
	import * as DropdownMenu from '#lib/components/ui/dropdown-menu/index.js';
	import * as Empty from '#lib/components/ui/empty/index.js';
	import * as Pagination from '#lib/components/ui/pagination/index.js';
	import * as Select from '#lib/components/ui/select/index.js';
	import * as Table from '#lib/components/ui/table/index.js';
	import type { List, StaffAccount } from '#lib/types.js';
	import AccountCreateDialog from './account-create-dialog.svelte';
	import AccountEditor from './account-editor.svelte';
	import AccountRowActions from './account-row-actions.svelte';
	import PasswordBadge from './password-badge.svelte';
	import SelectionCheckbox from './selection-checkbox.svelte';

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
	let selectedIds = $state<string[]>([]);
	let deleteTargets = $state<StaffAccount[]>([]);
	let deleteOpen = $state(false);

	const selected = $derived(accounts.find((account) => account.id === selectedId) ?? null);
	const selectedAccounts = $derived(
		accounts.filter((account) => selectedIds.includes(account.id))
	);
	const allSelected = $derived(
		accounts.length > 0 && selectedAccounts.length === accounts.length
	);
	const someSelected = $derived(selectedAccounts.length > 0 && !allSelected);

	const deleteAccounts = createMutation(() => ({
		mutationFn: async (targets: StaffAccount[]) => {
			const results = await Promise.allSettled(
				targets.map((account) =>
					api.delete(`${base}/${encodeURIComponent(account.id)}`)
				)
			);
			return {
				targets,
				failed: targets.filter((_, index) => results[index]?.status === 'rejected')
			};
		},
		onSuccess: async ({ targets, failed }) => {
			const failedIds = new Set(failed.map((account) => account.id));
			const deletedIds = new Set(
				targets.filter((account) => !failedIds.has(account.id)).map((account) => account.id)
			);
			selectedIds = selectedIds.filter((id) => !deletedIds.has(id));
			if (selectedId && deletedIds.has(selectedId)) {
				selectedId = null;
			}
			await queryClient.invalidateQueries({ queryKey });
			if (failed.length > 0) {
				notifyError(
					'Some accounts were not deleted',
					`${failed.length} of ${targets.length} could not be deleted. Try again.`
				);
				return;
			}
			notifySuccess(
				targets.length === 1 ? 'Account deleted' : 'Accounts deleted',
				targets.length === 1
					? 'The account and its sessions are gone.'
					: `${targets.length} accounts and their sessions are gone.`
			);
		},
		onError: (cause) => report(cause, 'Accounts could not be deleted')
	}));

	const features = tableFeatures({
		rowPaginationFeature,
		paginatedRowModel: createPaginatedRowModel()
	});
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
						disabled: deleteAccounts.isPending,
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

	const pagination = $derived(table.atoms.pagination.get());
	const total = $derived(table.getRowCount());
	const pageStart = $derived(
		total === 0 ? 0 : pagination.pageIndex * pagination.pageSize + 1
	);
	const pageEnd = $derived(
		Math.min((pagination.pageIndex + 1) * pagination.pageSize, total)
	);

	function toggleSelected(id: string, checked: boolean) {
		selectedIds = checked
			? [...selectedIds, id]
			: selectedIds.filter((selectedIdValue) => selectedIdValue !== id);
	}

	function toggleAll(checked: boolean) {
		selectedIds = checked ? accounts.map((account) => account.id) : [];
	}

	function clearSelection() {
		selectedIds = [];
	}

	function askDelete(account: StaffAccount) {
		// Close the editor so the confirmation is not left under its modal.
		selectedId = null;
		askDeleteMany([account]);
	}

	function askDeleteMany(targets: StaffAccount[]) {
		if (deleteAccounts.isPending || targets.length === 0) {
			return;
		}
		deleteTargets = targets;
		deleteOpen = true;
	}

	function confirmDelete() {
		if (deleteTargets.length === 0) {
			return;
		}
		const targets = deleteTargets;
		deleteOpen = false;
		deleteAccounts.mutate(targets);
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

<Card.Root>
	<Card.Content class="space-y-6">
		<div class="flex flex-wrap items-start justify-between gap-4">
			<div class="min-w-0 flex-1">
				<h1 class="text-3xl font-bold tracking-tight">{label}</h1>
				<p class="mt-2 text-muted-foreground">
					Create and manage {label.toLowerCase()}. Temporary passwords expire after 24 hours.
				</p>
			</div>
			<div class="shrink-0">
				<AccountCreateDialog {base} {targetRole} {queryKey} />
			</div>
		</div>

		<div>
			<div class="mb-3 flex flex-wrap items-center justify-between gap-2">
				<p class="text-sm text-muted-foreground">
					All {label.toLowerCase()} are shared across managers.
				</p>
				{#if list.data}
					<span class="text-sm text-muted-foreground">{accounts.length} total</span>
				{/if}
			</div>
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
					<Empty.Root class="border">
						<Empty.Header>
							<Empty.Media variant="icon">
								<UsersIcon />
							</Empty.Media>
							<Empty.Title>No {label.toLowerCase()} yet</Empty.Title>
							<Empty.Description>
								Create the first {single} to get started. Temporary passwords expire after 24
								hours.
							</Empty.Description>
						</Empty.Header>
					</Empty.Root>
				{:else}
					{#if selectedAccounts.length > 0}
						<div
							class="mb-3 flex flex-wrap items-center justify-between gap-3 rounded-lg border bg-muted/40 px-3 py-2"
						>
							<p class="text-sm font-medium">{selectedAccounts.length} selected</p>
							<div class="flex items-center gap-2">
								<Button variant="ghost" size="sm" onclick={clearSelection}>Clear</Button>
								<DropdownMenu.Root>
									<DropdownMenu.Trigger>
										{#snippet child({ props })}
											<Button {...props} variant="outline" size="sm">
												Bulk actions
											</Button>
										{/snippet}
									</DropdownMenu.Trigger>
									<DropdownMenu.Content align="end" class="w-48">
										<DropdownMenu.Item
											variant="destructive"
											onSelect={() => askDeleteMany(selectedAccounts)}
										>
											<Trash2Icon />
											Delete selected
										</DropdownMenu.Item>
									</DropdownMenu.Content>
								</DropdownMenu.Root>
							</div>
						</div>
					{/if}

					<div class="overflow-hidden rounded-lg border">
						<Table.Root>
							<Table.Header>
								<Table.Row>
									<Table.Head class="w-10">
										<SelectionCheckbox
											checked={allSelected}
											indeterminate={someSelected}
											label={`Select all ${label.toLowerCase()}`}
											onchange={toggleAll}
										/>
									</Table.Head>
									{#each table.getHeaderGroups() as headerGroup (headerGroup.id)}
										{#each headerGroup.headers as header (header.id)}
											{#if !header.isPlaceholder}
												<Table.Head
													class={header.column.id === 'actions' ? 'text-right' : undefined}
												>
													<FlexRender {header} />
												</Table.Head>
											{/if}
										{/each}
									{/each}
								</Table.Row>
							</Table.Header>
							<Table.Body>
								{#each table.getRowModel().rows as row (row.id)}
									<Table.Row
										data-state={selectedIds.includes(row.original.id)
											? 'selected'
											: undefined}
									>
										<Table.Cell>
											<SelectionCheckbox
												checked={selectedIds.includes(row.original.id)}
												label={`Select ${row.original.name}`}
												onchange={(checked) => toggleSelected(row.original.id, checked)}
											/>
										</Table.Cell>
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

					<div
						class="flex flex-col gap-3 pt-4 sm:flex-row sm:items-center sm:justify-between"
					>
						<p class="text-sm text-muted-foreground">
							Showing {pageStart}–{pageEnd} of {total}
						</p>
						<div class="flex flex-wrap items-center gap-3">
							<div class="flex items-center gap-2">
								<span class="text-sm text-muted-foreground">Rows per page</span>
								<Select.Root
									type="single"
									value={String(pagination.pageSize)}
									onValueChange={(value) => value && table.setPageSize(Number(value))}
								>
									<Select.Trigger size="sm" aria-label="Rows per page">
										{pagination.pageSize}
									</Select.Trigger>
									<Select.Content>
										{#each [5, 10, 20, 50] as size (size)}
											<Select.Item value={String(size)} label={`${size} per page`}>
												{size}
											</Select.Item>
										{/each}
									</Select.Content>
								</Select.Root>
							</div>
							<Pagination.Root
								count={total}
								perPage={pagination.pageSize}
								page={pagination.pageIndex + 1}
								onPageChange={(page) => table.setPageIndex(page - 1)}
								class="mx-0 w-auto"
							>
								{#snippet children({ pages, currentPage })}
									<Pagination.Content>
										<Pagination.Item>
											<Pagination.Previous />
										</Pagination.Item>
										{#each pages as item (item.key)}
											<Pagination.Item>
												{#if item.type === 'page'}
													<Pagination.Link
														page={item}
														isActive={item.value === currentPage}
													>
														{item.value}
													</Pagination.Link>
												{:else}
													<Pagination.Ellipsis />
												{/if}
											</Pagination.Item>
										{/each}
										<Pagination.Item>
											<Pagination.Next />
										</Pagination.Item>
									</Pagination.Content>
								{/snippet}
							</Pagination.Root>
						</div>
					</div>
				{/if}
			{/if}
		</div>

		{#if selected}
			{#key selected.id}
				<Dialog.Root
					open
					onOpenChange={(open) => {
						if (!open) selectedId = null;
					}}
				>
					<Dialog.Content class="max-h-[90vh] gap-5 overflow-y-auto p-5 sm:max-w-lg sm:p-6 lg:max-w-2xl">
						<Dialog.Header class="border-b pb-4">
							<Dialog.Title>Edit {single}</Dialog.Title>
							<Dialog.Description class="flex flex-wrap items-center gap-2">
								<span>{selected.name} · {selected.email}</span>
								<PasswordBadge temporary={selected.must_change_password} />
							</Dialog.Description>
						</Dialog.Header>
						<AccountEditor
							account={selected}
							{base}
							{targetRole}
							{queryKey}
							deleting={deleteAccounts.isPending}
							onDelete={askDelete}
						/>
					</Dialog.Content>
				</Dialog.Root>
			{/key}
		{/if}
	</Card.Content>
</Card.Root>

<AlertDialog.Root bind:open={deleteOpen}>
	<AlertDialog.Content>
		<AlertDialog.Header>
			<AlertDialog.Title>
				{deleteTargets.length === 1
					? `Delete ${deleteTargets[0]?.name}?`
					: `Delete ${deleteTargets.length} accounts?`}
			</AlertDialog.Title>
			<AlertDialog.Description>
				{#if deleteTargets.length === 1}
					{deleteTargets[0]?.email} and all its sessions will be removed. This cannot be undone.
				{:else}
					The selected accounts and all their sessions will be removed. This cannot be undone.
				{/if}
			</AlertDialog.Description>
		</AlertDialog.Header>
		<AlertDialog.Footer>
			<AlertDialog.Cancel>Cancel</AlertDialog.Cancel>
			<AlertDialog.Action
				variant="destructive"
				onclick={confirmDelete}
				disabled={deleteAccounts.isPending}
			>
				{deleteAccounts.isPending ? 'Deleting…' : 'Delete'}
			</AlertDialog.Action>
		</AlertDialog.Footer>
	</AlertDialog.Content>
</AlertDialog.Root>
