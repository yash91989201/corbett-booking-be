<script lang="ts">
	import { goto } from '$app/navigation';
	import { createQuery, useQueryClient } from '@tanstack/svelte-query';
	import { api } from '#lib/api.js';
	import { BookingEditor } from '#lib/components/bookings/booking-editor/index.js';
	import type { PassengerDocumentUpload } from '#lib/components/bookings/booking-editor/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Card from '#lib/components/ui/card/index.js';
	import { clearBookingDraft } from '#lib/booking-draft.js';
	import { bookingsQueryKey, staffQueryKey, staysQueryKey } from '#lib/query.js';
	import { session } from '#lib/session.svelte.js';
	import type {
		BookingOptions,
		BookingResponse,
		BookingWrite,
		CatalogList,
		List,
		StaffAccount
	} from '#lib/types.js';

	const queryClient = useQueryClient();
	const accountId = $derived(session.account?.user.id ?? '');
	const draftKey = $derived(`new:${accountId}`);
	const listKey = $derived(bookingsQueryKey('admin', accountId));
	const agentsKey = $derived(staffQueryKey('agent', accountId));

	const agentsQuery = createQuery(() => ({
		queryKey: agentsKey,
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

	async function save(body: BookingWrite, documents: PassengerDocumentUpload[]): Promise<void> {
		const form = new FormData();
		form.set('booking', new Blob([JSON.stringify(body)], { type: 'application/json' }));
		for (const document of documents) {
			form.set(
				`passengers[${document.position}].documents.${document.side}`,
				document.file,
				document.file.name
			);
		}
		const answer = await api.post<BookingResponse>('/api/v1/bookings', { form });
		clearBookingDraft(draftKey);
		// The booking is already created; a stale list refetch stays a
		// query-level error and never fails the write.
		await queryClient.invalidateQueries({ queryKey: listKey }).catch(() => {});
		await goto(`/console/bookings/${answer.booking.id}`);
	}

	function retry(): void {
		void agentsQuery.refetch();
		void optionsQuery.refetch();
		void staysQuery.refetch();
	}
</script>

{#if agentsQuery.isLoading || optionsQuery.isLoading || staysQuery.isLoading}
	<p class="text-sm text-muted-foreground">Loading…</p>
{:else if (agentsQuery.isError && !agentsQuery.data) || (optionsQuery.isError && !optionsQuery.data) || (staysQuery.isError && !staysQuery.data)}
	<Card.Root>
		<Card.Content class="flex flex-col items-start gap-3">
			<p class="text-sm text-muted-foreground">The booking form could not be loaded.</p>
			<Button variant="outline" onclick={retry}>Retry</Button>
		</Card.Content>
	</Card.Root>
{:else}
	<BookingEditor
		mode="create"
		agents={agentsQuery.data?.items ?? []}
		stays={staysQuery.data?.items ?? []}
		nationalities={optionsQuery.data?.nationalities ?? []}
		otpPaths={optionsQuery.data?.otp_paths ?? []}
		draftKey={draftKey}
		detailHref={null}
		onSave={save}
	/>
{/if}
