<script lang="ts">
	import { createMutation, createQuery, useQueryClient, type CreateQueryResult } from '@tanstack/svelte-query';
	import { goto } from '$app/navigation';
	import PencilIcon from '@lucide/svelte/icons/pencil';
	import Trash2Icon from '@lucide/svelte/icons/trash-2';
	import UserPlusIcon from '@lucide/svelte/icons/user-plus';
	import { api, ApiError } from '#lib/api.js';
	import { notifyError, notifyFailure, notifySuccess } from '#lib/notify.js';
	import { bookingQueryKey, bookingsQueryKey } from '#lib/query.js';
	import { session } from '#lib/session.svelte.js';
	import type {
		BookingResponse,
		List,
		PassengerSummary,
		StaffAccount
	} from '#lib/types.js';
	import BookingDocuments from '#lib/components/bookings/booking-documents.svelte';
	import BookingHistory from './booking-history.svelte';
	import BookingLogs from './booking-logs.svelte';
	import BookingOverview from '#lib/components/bookings/booking-overview.svelte';
	import BookingResult from './booking-result.svelte';
	import BookingStatusBadge from '#lib/components/bookings/booking-status-badge.svelte';
	import BookingKindBadge from '#lib/components/bookings/booking-kind-badge.svelte';
	import PassengerIdentity from '#lib/components/bookings/passenger-identity.svelte';
	import * as AlertDialog from '#lib/components/ui/alert-dialog/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Card from '#lib/components/ui/card/index.js';
	import * as Dialog from '#lib/components/ui/dialog/index.js';
	import * as Select from '#lib/components/ui/select/index.js';
	import * as Tabs from '#lib/components/ui/tabs/index.js';

	let {
		id,
		agents
	}: {
		id: string;
		agents: CreateQueryResult<List<StaffAccount>>;
	} = $props();

	const queryClient = useQueryClient();
	const accountId = $derived(session.account?.user.id ?? '');
	const queryKey = $derived(bookingQueryKey('admin', accountId, id));

	const detail = createQuery(() => ({
		queryKey,
		queryFn: ({ signal }) =>
			api.get<BookingResponse>(`/api/v1/bookings/${encodeURIComponent(id)}`, { signal }),
		enabled: accountId !== '' && id !== ''
	}));

	// A denied or expired request rechecks the session instead of leaving
	// protected rows under a stale identity.
	$effect(() => {
		const error = detail.error;
		if (error instanceof ApiError && (error.status === 401 || error.status === 403)) {
			session.refresh().catch(() => {
				// The next load reports the failure.
			});
		}
	});

	const booking = $derived(detail.data?.booking ?? null);
	const editable = $derived(booking?.status === 'CREATED');
	const agentList = $derived(agents.data?.items ?? []);
	const agentName = $derived(
		booking?.agent_id
			? (agentList.find((agent) => agent.id === booking.agent_id)?.name ?? '…')
			: null
	);

	let tab = $state('detail');
	let reassignOpen = $state(false);
	let targetAgentId = $state('');
	let deleteOpen = $state(false);

	const reassign = createMutation(() => ({
		mutationFn: async (agentId: string) => {
			if (!booking) {
				throw new Error('The booking is not loaded yet.');
			}
			return api.patch(`/api/v1/bookings/${encodeURIComponent(id)}`, {
				body: { agent_id: agentId, expected_revision: booking.config_revision }
			});
		},
		onSuccess: async () => {
			reassignOpen = false;
			await queryClient.invalidateQueries({ queryKey });
			await queryClient.invalidateQueries({
				queryKey: bookingsQueryKey('admin', accountId)
			});
			notifySuccess('Booking reassigned', `${booking?.name ?? 'The booking'} has a new agent.`);
		},
		onError: async (cause) => {
			// A conflict means the shown revision is stale or the booking
			// started; reload so the admin sees the current booking.
			if (cause instanceof ApiError && cause.status === 409) {
				reassignOpen = false;
				await detail.refetch();
				notifyError('The booking changed', cause.message);
				return;
			}
			report(cause, 'Booking could not be reassigned');
		}
	}));

	const remove = createMutation(() => ({
		mutationFn: async () => api.delete(`/api/v1/bookings/${encodeURIComponent(id)}`),
		onSuccess: async () => {
			deleteOpen = false;
			await queryClient.invalidateQueries({
				queryKey: bookingsQueryKey('admin', accountId)
			});
			notifySuccess('Booking deleted', `${booking?.name ?? 'The booking'} is gone.`);
			await goto('/console/bookings');
		},
		onError: async (cause) => {
			if (cause instanceof ApiError && cause.status === 409) {
				deleteOpen = false;
				await detail.refetch();
				notifyError('The booking changed', cause.message);
				return;
			}
			report(cause, 'Booking could not be deleted');
		}
	}));

	const busy = $derived(reassign.isPending || remove.isPending);

	function askReassign() {
		if (!booking || busy) {
			return;
		}
		targetAgentId = '';
		reassignOpen = true;
	}

	function confirmReassign() {
		if (targetAgentId === '' || reassign.isPending) {
			return;
		}
		reassign.mutate(targetAgentId);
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

{#snippet passengerActions(passenger: PassengerSummary)}
	{#if booking}
		<PassengerIdentity bookingId={booking.id} passengerId={passenger.id} />
		<BookingDocuments
			bookingId={booking.id}
			{passenger}
			canManage={booking.status === 'CREATED'}
			onchange={() => queryClient.invalidateQueries({ queryKey })}
		/>
	{/if}
{/snippet}

{#if detail.isPending}
	<p class="text-sm text-muted-foreground">Loading…</p>
{:else if detail.isError || !booking}
	<div class="flex flex-col items-start gap-3">
		<p class="text-sm text-destructive">
			{detail.error instanceof ApiError && detail.error.status === 404
				? 'The booking was not found.'
				: (detail.error instanceof Error ? detail.error.message : 'Booking could not be loaded')}
		</p>
		<div class="flex items-center gap-2">
			<Button variant="outline" size="sm" onclick={() => detail.refetch()} disabled={detail.isFetching}>
				{detail.isFetching ? 'Retrying…' : 'Retry'}
			</Button>
			<Button variant="ghost" size="sm" onclick={() => goto('/console/bookings')}>
				Back to bookings
			</Button>
		</div>
	</div>
{:else}
	<div aria-busy={busy} class="space-y-6">
		<div class="flex flex-col gap-3 sm:flex-row sm:flex-wrap sm:items-start sm:justify-between">
			<div class="min-w-0 flex-1">
				<div class="flex flex-wrap items-center gap-3">
					<h1 class="min-w-0 break-words text-2xl font-bold tracking-tight sm:text-3xl">{booking.name}</h1>
					<BookingStatusBadge status={booking.status} />
					<BookingKindBadge kind={booking.kind} />
				</div>
				<p class="mt-2 flex flex-wrap items-center gap-x-2 gap-y-1 text-xs text-muted-foreground">
					<span class="font-mono break-all">{booking.id}</span>
					<span aria-hidden="true">·</span>
					<span class="tabular-nums">Revision {booking.config_revision}</span>
				</p>
			</div>
			{#if editable}
				<div class="flex shrink-0 flex-wrap items-center gap-2">
					<Button
						variant="outline"
						size="sm"
						onclick={() => goto(`/console/bookings/${encodeURIComponent(booking.id)}/edit`)}
						disabled={busy}
					>
						<PencilIcon />
						Edit
					</Button>
					<Button variant="outline" size="sm" onclick={askReassign} disabled={busy}>
						<UserPlusIcon />
						Reassign
					</Button>
					<Button
						variant="destructive"
						size="sm"
						onclick={() => (deleteOpen = true)}
						disabled={busy}
					>
						<Trash2Icon />
						Delete
					</Button>
				</div>
			{/if}
		</div>

		<Tabs.Root bind:value={tab}>
			<Tabs.List aria-label="Booking views">
				<Tabs.Trigger value="detail">Detail</Tabs.Trigger>
				<Tabs.Trigger value="history">Change history</Tabs.Trigger>
				<Tabs.Trigger value="logs">Run logs</Tabs.Trigger>
			</Tabs.List>
		</Tabs.Root>

		{#if tab === 'detail'}
			<BookingOverview {booking} {agentName} {passengerActions} />
			{#if booking.result}
				<div class="mt-4">
					<BookingResult result={booking.result} />
				</div>
			{/if}
		{:else if tab === 'history'}
			<Card.Root>
				<Card.Header>
					<Card.Title>Change history</Card.Title>
					<Card.Description>Staff edits with the names that changed.</Card.Description>
				</Card.Header>
				<Card.Content>
					<BookingHistory bookingId={booking.id} />
				</Card.Content>
			</Card.Root>
		{:else}
			<Card.Root>
				<Card.Header>
					<Card.Title>Run logs</Card.Title>
					<Card.Description>Automation steps for this booking.</Card.Description>
				</Card.Header>
				<Card.Content>
					<BookingLogs bookingId={booking.id} />
				</Card.Content>
			</Card.Root>
		{/if}
	</div>
{/if}

<Dialog.Root bind:open={reassignOpen}>
	<Dialog.Content class="sm:max-w-md">
		<Dialog.Header>
			<Dialog.Title>Reassign {booking?.name ?? 'booking'}?</Dialog.Title>
			<Dialog.Description>
				Choose the agent who takes over this booking. The change uses the currently shown
				revision; a conflict reloads the booking.
			</Dialog.Description>
		</Dialog.Header>
		{#if agents.isPending}
			<p class="text-sm text-muted-foreground">Loading agents…</p>
		{:else if agents.isError}
			<div class="flex flex-col items-start gap-3">
				<p class="text-sm text-destructive">
					{agents.error instanceof Error ? agents.error.message : 'Agents could not be loaded'}
				</p>
				<Button
					variant="outline"
					size="sm"
					onclick={() => agents.refetch()}
					disabled={agents.isFetching}
				>
					{agents.isFetching ? 'Retrying…' : 'Retry'}
				</Button>
			</div>
		{:else if agentList.length === 0}
			<p class="text-sm text-muted-foreground">No agents yet.</p>
		{:else}
			<Select.Root
				type="single"
				value={targetAgentId}
				onValueChange={(value) => (targetAgentId = value ?? '')}
			>
				<Select.Trigger aria-label="Target agent">
					{targetAgentId === ''
						? 'Choose an agent'
						: (agentList.find((agent) => agent.id === targetAgentId)?.name ?? '…')}
				</Select.Trigger>
				<Select.Content>
					{#each agentList as agent (agent.id)}
						<Select.Item value={agent.id} label={agent.name}>{agent.name}</Select.Item>
					{/each}
				</Select.Content>
			</Select.Root>
		{/if}
		<Dialog.Footer>
			<Button variant="outline" onclick={() => (reassignOpen = false)}>Cancel</Button>
			<Button
				onclick={confirmReassign}
				disabled={targetAgentId === '' || reassign.isPending || agentList.length === 0}
			>
				{reassign.isPending ? 'Reassigning…' : 'Reassign'}
			</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>

<AlertDialog.Root bind:open={deleteOpen}>
	<AlertDialog.Content>
		<AlertDialog.Header>
			<AlertDialog.Title>Delete {booking?.name ?? 'this booking'}?</AlertDialog.Title>
			<AlertDialog.Description>
				The booking will be removed. This cannot be undone.
			</AlertDialog.Description>
		</AlertDialog.Header>
		<AlertDialog.Footer>
			<AlertDialog.Cancel>Cancel</AlertDialog.Cancel>
			<AlertDialog.Action
				variant="destructive"
				onclick={() => remove.mutate()}
				disabled={remove.isPending}
			>
				{remove.isPending ? 'Deleting…' : 'Delete'}
			</AlertDialog.Action>
		</AlertDialog.Footer>
	</AlertDialog.Content>
</AlertDialog.Root>
