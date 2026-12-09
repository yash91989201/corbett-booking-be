<script lang="ts">
	import { page } from '$app/state';
	import { createQuery, useQueryClient } from '@tanstack/svelte-query';
	import { api, ApiError } from '#lib/api.js';
	import AgentBookingDetail from '#lib/components/bookings/agent-booking-detail.svelte';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Card from '#lib/components/ui/card/index.js';
	import { bookingQueryKey } from '#lib/query.js';
	import { session } from '#lib/session.svelte.js';
	import type { BookingResponse } from '#lib/types.js';

	const queryClient = useQueryClient();
	const id = $derived(page.params.id ?? '');
	const backHref = '/dashboard/bookings';
	const accountId = $derived(session.account?.user.id ?? '');
	const queryKey = $derived(bookingQueryKey('agent', accountId, id));

	const detail = createQuery(() => ({
		queryKey,
		queryFn: ({ signal }) =>
			api.get<BookingResponse>(`/api/v1/bookings/${encodeURIComponent(id)}`, { signal }),
		enabled: accountId !== '' && id !== ''
	}));

	let revoked = $state(false);

	// A booking reassigned away answers 403/404. Drop the cached detail so no
	// stale data renders and show the way back instead.
	$effect(() => {
		const error = detail.error;
		if (
			!revoked &&
			error instanceof ApiError &&
			(error.status === 403 || error.status === 404)
		) {
			revoked = true;
			void queryClient.removeQueries({ queryKey });
		} else if (error instanceof ApiError && error.status === 401) {
			session.refresh().catch(() => {
				// The next load reports the failure.
			});
		}
	});
</script>

{#if revoked || (detail.isError && !detail.data && detail.error instanceof ApiError && (detail.error.status === 403 || detail.error.status === 404))}
	<Card.Root>
		<Card.Content class="flex flex-col items-start gap-3">
			<p class="text-sm font-medium">This booking is no longer assigned to you.</p>
			<p class="text-sm text-muted-foreground">
				It may have been reassigned or removed. Your assigned bookings are listed
				under Bookings.
			</p>
			<Button variant="outline" href={backHref}>Back to bookings</Button>
		</Card.Content>
	</Card.Root>
{:else if detail.isLoading}
	<p class="text-sm text-muted-foreground">Loading…</p>
{:else if detail.isError && !detail.data}
	<Card.Root>
		<Card.Content class="flex flex-col items-start gap-3">
			<p class="text-sm text-destructive">
				{detail.error instanceof Error ? detail.error.message : 'Booking could not be loaded'}
			</p>
			<Button
				variant="outline"
				size="sm"
				onclick={() => detail.refetch()}
				disabled={detail.isFetching}
			>
				{detail.isFetching ? 'Retrying…' : 'Retry'}
			</Button>
		</Card.Content>
	</Card.Root>
{:else if detail.data}
	{#if detail.isError}
		<div class="mb-4 flex flex-wrap items-center justify-between gap-3">
			<p class="text-sm text-destructive">The booking could not be refreshed.</p>
			<Button
				variant="outline"
				size="sm"
				onclick={() => detail.refetch()}
				disabled={detail.isFetching}
			>
				{detail.isFetching ? 'Retrying…' : 'Retry'}
			</Button>
		</div>
	{/if}
	{#key detail.data.booking.id}
		<AgentBookingDetail
			booking={detail.data.booking}
			{queryKey}
			{backHref}
			onRevoked={() => {
				revoked = true;
			}}
		/>
	{/key}
{/if}
