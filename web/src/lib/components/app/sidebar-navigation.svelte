<script lang="ts">
	import TicketIcon from '@lucide/svelte/icons/ticket';
	import { page } from '$app/state';
	import ShieldIcon from '@lucide/svelte/icons/shield';
	import UserIcon from '@lucide/svelte/icons/user';
	import UsersIcon from '@lucide/svelte/icons/users';
	import * as Sidebar from '#lib/components/ui/sidebar/index.js';
	import { session } from '#lib/session.svelte.js';

	type Icon = typeof ShieldIcon;
	const items = $derived.by((): { href: string; label: string; Icon: Icon }[] => {
		switch (session.account?.user.role) {
			case 'super_admin':
				return [{ href: '/platform', label: 'Admins', Icon: ShieldIcon }];
			case 'admin':
				return [
					{ href: '/console', label: 'Agents', Icon: UsersIcon },
					{ href: '/console/bookings', label: 'Bookings', Icon: TicketIcon }
				];
			case 'agent':
				return [
					{ href: '/dashboard', label: 'My account', Icon: UserIcon },
					{ href: '/dashboard/bookings', label: 'Bookings', Icon: TicketIcon }
				];
			default:
				return [];
		}
	});
</script>

{#snippet link(href: string, label: string, Icon: Icon)}
	<Sidebar.MenuItem>
		<Sidebar.MenuButton isActive={page.url.pathname === href}>
			{#snippet child({ props })}
				<a {href} {...props}>
					<Icon class="size-4" />
					<span>{label}</span>
				</a>
			{/snippet}
		</Sidebar.MenuButton>
	</Sidebar.MenuItem>
{/snippet}

{#each items as item (item.href)}
	{@render link(item.href, item.label, item.Icon)}
{/each}
