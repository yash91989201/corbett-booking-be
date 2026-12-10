<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { createQuery, useQueryClient } from '@tanstack/svelte-query';
	import { api } from '#lib/api.js';
	import { canEditBooking } from '#lib/booking.js';
	import { clearBookingDraft } from '#lib/booking-draft.js';
	import { BookingEditor } from '#lib/components/bookings/booking-editor/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Card from '#lib/components/ui/card/index.js';
	import { bookingQueryKey, bookingsQueryKey, staffQueryKey, staysQueryKey } from '#lib/query.js';
	import { session } from '#lib/session.svelte.js';
	import type {
		BookingDetail,
		BookingOptions,
		BookingResponse,
		BookingWrite,
		CatalogList,
		List,
		StaffAccount
	} from '#lib/types.js';

	const queryClient = useQueryClient();
	const id = $derived(page.params.id ?? '');
	const detailHref = $derived(`/console/bookings/${encodeURIComponent(id)}`);
	const accountId = $derived(session.account?.user.id ?? '');
	const draftKey = $derived(`edit:${accountId}:${id}`);
	const listKey = $derived(bookingsQueryKey('admin', accountId));

	const detail = createQuery(() => ({
		queryKey: bookingQueryKey('admin', accountId, id),
		queryFn: ({ signal }) =>
			api.get<BookingResponse>(`/api/v1/bookings/${encodeURIComponent(id)}`, { signal }),
		enabled: accountId !== '' && id !== ''
	}));
	const agentsQuery = createQuery(() => ({
		queryKey: staffQueryKey('agent', accountId),
		queryFn: ({ signal }) => api.get<List<StaffAccount>>('/api/v1/agents', { signal }),
		enabled: accountId !== ''
	}));
	const optionsQuery = createQuery(() => ({
		queryKey: ['booking-options'] as const,
		queryFn: ({ signal }) => api.get<BookingOptions>('/api/v1/bookings/options', { signal }),
		enabled: accountId !== ''
	}));
	const staysQuery = createQuery(() => ({
		queryKey: staysQueryKey(accountId),
		queryFn: ({ signal }) => api.get<CatalogList>('/api/v1/stays', { signal }),
		enabled: accountId !== ''
	}));

	// The revision the next save sends. A reload after a stale conflict moves
	// it to the latest version.
	let revision = $state(0);
	$effect(() => {
		if (detail.data && revision === 0) {
			revision = detail.data.booking.config_revision;
		}
	});

	async function save(body: BookingWrite): Promise<void> {
		await api.patch<BookingResponse>(`/api/v1/bookings/${encodeURIComponent(id)}`, {
			body: { ...body, expected_revision: revision }
		});
		clearBookingDraft(draftKey);
		// The booking is already saved; a stale list refetch stays a
		// query-level error and never fails the write.
		await queryClient.invalidateQueries({ queryKey: listKey }).catch(() => {});
		await goto(detailHref);
	}

	async function reload(): Promise<BookingDetail | null> {
		const fresh = await detail.refetch();
		const booking = fresh.data?.booking ?? null;
		if (booking) {
			revision = booking.config_revision;
		}
		return booking;
	}

	function retry(): void {
		void detail.refetch();
		void agentsQuery.refetch();
		void optionsQuery.refetch();
		void staysQuery.refetch();
	}
</script>

{#if detail.isLoading || agentsQuery.isLoading || optionsQuery.isLoading || staysQuery.isLoading}
	<p class="text-sm text-muted-foreground">Loading…</p>
{:else if (detail.isError && !detail.data) || (agentsQuery.isError && !agentsQuery.data) || (optionsQuery.isError && !optionsQuery.data) || (staysQuery.isError && !staysQuery.data)}
	<Card.Root>
		<Card.Content class="flex flex-col items-start gap-3">
			<p class="text-sm text-muted-foreground">The booking could not be loaded.</p>
			<Button variant="outline" onclick={retry}>Retry</Button>
		</Card.Content>
	</Card.Root>
{:else if detail.data && !canEditBooking(detail.data.booking.status)}
	<Card.Root>
		<Card.Content class="flex flex-col items-start gap-3">
			<p class="text-sm">
				This booking is {detail.data.booking.status.toLowerCase()} and can no longer be
				edited.
			</p>
			<Button variant="outline" href={detailHref}>Back to detail</Button>
		</Card.Content>
	</Card.Root>
{:else if detail.data}
	{#key `${detail.data.booking.id}-${revision}`}
		<BookingEditor
			mode="edit"
			initial={detail.data.booking}
			agents={agentsQuery.data?.items ?? []}
			stays={staysQuery.data?.items ?? []}
			nationalities={optionsQuery.data?.nationalities ?? []}
			otpPaths={optionsQuery.data?.otp_paths ?? []}
			draftKey={draftKey}
			{detailHref}
			onSave={save}
			onReload={reload}
		/>
	{/key}
{/if}
