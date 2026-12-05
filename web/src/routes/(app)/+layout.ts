import { redirect } from '@sveltejs/kit';
import { roleHome } from '#lib/roles.js';
import { session } from '#lib/session.svelte.js';
import type { LayoutLoad } from './$types';

export const load: LayoutLoad = async ({ fetch, url }) => {
	const account = await session.load(fetch);
	if (!account) {
		redirect(307, '/login');
	}
	if (account.user.must_change_password) {
		redirect(307, '/auth/change-password');
	}
	const required = url.pathname.startsWith('/platform')
		? 'super_admin'
		: url.pathname.startsWith('/console')
			? 'admin'
			: 'agent';
	if (account.user.role !== required) {
		redirect(307, roleHome(account.user.role));
	}
};
