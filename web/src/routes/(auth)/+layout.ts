import { redirect } from '@sveltejs/kit';
import { roleHome } from '#lib/roles.js';
import { session } from '#lib/session.svelte.js';
import type { LayoutLoad } from './$types';

// Signed-in users with a normal session skip the sign-in pages.
export const load: LayoutLoad = async ({ fetch, url }) => {
	const account = await session.current(fetch);
	if (account && !account.user.must_change_password && url.pathname !== '/auth/change-password') {
		redirect(307, roleHome(account.user.role));
	}
};
