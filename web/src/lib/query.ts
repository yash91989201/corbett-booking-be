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
