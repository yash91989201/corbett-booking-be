<script lang="ts">
	import { createQuery } from '@tanstack/svelte-query';
	import { api, ApiError } from '#lib/api.js';
	import { formatIndiaDayTime } from '#lib/format.js';
	import { bookingsQueryKey } from '#lib/query.js';
	import { session } from '#lib/session.svelte.js';
	import BookingStatusBadge from '#lib/components/bookings/booking-status-badge.svelte';
	import BookingKindBadge from '#lib/components/bookings/booking-kind-badge.svelte';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Card from '#lib/components/ui/card/index.js';
	import * as Empty from '#lib/components/ui/empty/index.js';
	import * as Table from '#lib/components/ui/table/index.js';
	import type { BookingList } from '#lib/types.js';

	const accountId = $derived(session.account?.user.id ?? '');
	const baseKey = $derived(bookingsQueryKey('agent', accountId));

	// Opaque cursor pages: the stack behind the current cursor lets Previous
	// walk back without the server remembering anything.
	let cursor = $state<string | null>(null);
	let behind: (string | null)[] = $state([]);
	const queryKey = $derived([...baseKey, cursor]);

	const list = createQuery(() => ({
		queryKey,
		queryFn: ({ signal }) =>
			api.get<BookingList>('/api/v1/bookings', {
				signal,
				query: { limit: 25, cursor: cursor ?? undefined }
			}),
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

	const items = $derived(list.data?.items ?? []);
	const nextCursor = $derived(list.data?.next_cursor ?? null);

	function next(): void {
		if (nextCursor) {
			behind = [...behind, cursor];
			cursor = nextCursor;
		}
	}

	function previous(): void {
		const [head, ...rest] = behind.toReversed();
		if (head !== undefined) {
			cursor = head;
			behind = rest.toReversed();
		}
	}
</script>

<Card.Root>
	<Card.Header>
		<Card.Title>Assigned bookings</Card.Title>
		<Card.Description>Bookings currently assigned to you.</Card.Description>
	</Card.Header>
	<Card.Content>
		{#if list.isLoading}
			<p class="text-sm text-muted-foreground">Loading…</p>
		{:else if list.isError && !list.data}
			<div class="flex flex-col items-start gap-3">
				<p class="text-sm text-destructive">
					{list.error instanceof Error ? list.error.message : 'Bookings could not be loaded'}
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
			{#if items.length === 0}
				<Empty.Root class="border">
					<Empty.Header>
						<Empty.Title>No assigned bookings</Empty.Title>
						<Empty.Description>
							Bookings assigned to you will appear here.
						</Empty.Description>
					</Empty.Header>
				</Empty.Root>
			{:else}
				<!-- Narrow widths get a list; wider screens get the table. -->
				<ul class="space-y-2 md:hidden">
					{#each items as booking (booking.id)}
						<li class="flex items-center justify-between gap-3 rounded-lg border p-3">
							<div class="min-w-0">
								<p class="flex items-center gap-2 font-medium">
									<span class="truncate">{booking.name}</span>
									<BookingKindBadge kind={booking.kind} />
								</p>
								<p class="text-sm text-muted-foreground">
									{formatIndiaDayTime(booking.scheduled_at)}
								</p>
								<div class="mt-1">
									<BookingStatusBadge status={booking.status} />
								</div>
							</div>
							<Button
								variant="outline"
								size="sm"
								href={`/dashboard/bookings/${encodeURIComponent(booking.id)}`}
							>
								Open
							</Button>
						</li>
					{/each}
				</ul>

				<div class="hidden overflow-hidden rounded-lg border md:block">
					<Table.Root>
						<Table.Header>
							<Table.Row>
								<Table.Head>Name</Table.Head>
								<Table.Head>Scheduled</Table.Head>
								<Table.Head>Status</Table.Head>
								<Table.Head><span class="sr-only">Actions</span></Table.Head>
							</Table.Row>
						</Table.Header>
						<Table.Body>
							{#each items as booking (booking.id)}
								<Table.Row>
									<Table.Cell class="font-medium">
										<span class="flex items-center gap-2">
											<span>{booking.name}</span>
											<BookingKindBadge kind={booking.kind} />
										</span>
									</Table.Cell>
									<Table.Cell>{formatIndiaDayTime(booking.scheduled_at)}</Table.Cell>
									<Table.Cell>
										<BookingStatusBadge status={booking.status} />
									</Table.Cell>
									<Table.Cell class="text-right">
										<Button
											variant="outline"
											size="sm"
											href={`/dashboard/bookings/${encodeURIComponent(booking.id)}`}
										>
											Open
										</Button>
									</Table.Cell>
								</Table.Row>
							{/each}
						</Table.Body>
					</Table.Root>
				</div>

				<div class="mt-4 flex items-center justify-between gap-3">
					<Button
						variant="outline"
						size="sm"
						disabled={behind.length === 0 || list.isFetching}
						onclick={previous}
					>
						Previous
					</Button>
					<Button
						variant="outline"
						size="sm"
						disabled={!nextCursor || list.isFetching}
						onclick={next}
					>
						Next
					</Button>
				</div>
			{/if}
		{/if}
	</Card.Content>
</Card.Root>
