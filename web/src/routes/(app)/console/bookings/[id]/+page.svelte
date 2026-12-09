<script lang="ts">
	import { page } from '$app/state';
	import { createQuery } from '@tanstack/svelte-query';
	import { api } from '#lib/api.js';
	import AdminBookingDetail from '#lib/components/bookings/admin-booking-detail.svelte';
	import { staffQueryKey } from '#lib/query.js';
	import { session } from '#lib/session.svelte.js';
	import type { List, StaffAccount } from '#lib/types.js';

	const id = $derived(page.params.id ?? '');
	const accountId = $derived(session.account?.user.id ?? '');

	// Loaded here so the detail's conditional child can remount without
	// interrupting the request.
	const agents = createQuery(() => ({
		queryKey: staffQueryKey('agent', accountId),
		queryFn: ({ signal }) => api.get<List<StaffAccount>>('/api/v1/agents', { signal }),
		enabled: accountId !== ''
	}));
</script>

{#if id !== ''}
	<AdminBookingDetail {id} {agents} />
{:else}
	<p class="text-sm text-destructive">The booking was not found.</p>
{/if}
