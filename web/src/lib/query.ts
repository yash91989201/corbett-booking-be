import { QueryClient } from '@tanstack/svelte-query';
import { ApiError } from './api.js';

// One in-memory client for the SPA. Storage would make sensitive staff lists
// harder to remove on sign-out, so nothing is persisted.
export const queryClient = new QueryClient({
	defaultOptions: {
		queries: {
			// Authorization and validation answers do not improve on retry.
			retry: (failureCount, error) =>
				!(error instanceof ApiError && [401, 403, 422].includes(error.status)) &&
				failureCount < 1
		}
	}
});

// Staff lists are scoped to the signed-in account and the managed role.
export function staffQueryKey(role: 'admin' | 'agent', accountId: string) {
	return ['staff', role, accountId] as const;
}

// Booking data is scoped by role and account, so a new sign-in never reads
// the previous account's list or detail.
export function bookingsQueryKey(role: 'admin' | 'agent', accountId: string) {
	return ['bookings', role, accountId] as const;
}

export function bookingQueryKey(role: 'admin' | 'agent', accountId: string, id: string) {
	return ['booking', role, accountId, id] as const;
}

// Stay catalog is admin-only; scope by account like other staff-scoped lists.
export function staysQueryKey(accountId: string) {
	return ['stays', accountId] as const;
}
