import BedDoubleIcon from '@lucide/svelte/icons/bed-double';
import ShieldIcon from '@lucide/svelte/icons/shield';
import TicketIcon from '@lucide/svelte/icons/ticket';
import UserIcon from '@lucide/svelte/icons/user';
import UsersIcon from '@lucide/svelte/icons/users';
import type { StaffRole } from './types.js';

export type NavIcon = typeof TicketIcon;

export interface NavItem {
	href: string;
	label: string;
	Icon: NavIcon;
}

export interface Crumb {
	label: string;
	href?: string;
}

export function navItems(role: StaffRole | '' | null | undefined): NavItem[] {
	switch (role) {
		case 'super_admin':
			return [{ href: '/platform', label: 'Admins', Icon: ShieldIcon }];
		case 'admin':
			return [
				{ href: '/console', label: 'Agents', Icon: UsersIcon },
				{ href: '/console/bookings', label: 'Bookings', Icon: TicketIcon },
				{ href: '/console/stays', label: 'Stays', Icon: BedDoubleIcon }
			];
		case 'agent':
			return [
				{ href: '/dashboard', label: 'My account', Icon: UserIcon },
				{ href: '/dashboard/bookings', label: 'Bookings', Icon: TicketIcon }
			];
		default:
			return [];
	}
}

function rootItem(pathname: string, items: NavItem[]): NavItem | undefined {
	return items.reduce<NavItem | undefined>(
		(best, item) =>
			(pathname === item.href || pathname.startsWith(`${item.href}/`)) &&
			(!best || item.href.length > best.href.length)
				? item
				: best,
		undefined
	);
}

// The longest nav prefix owns the route, so /console/bookings marks Bookings.
export function activeHref(pathname: string, items: NavItem[]): string {
	return rootItem(pathname, items)?.href ?? '';
}

// Breadcrumbs use the nav label for the section root and the page title as the leaf.
export function breadcrumbsFor(pathname: string, title: string, items: NavItem[]): Crumb[] {
	const root = rootItem(pathname, items);
	if (!root) {
		return title === '' ? [] : [{ label: title }];
	}
	if (pathname === root.href || title === '' || title === root.label) {
		return [{ label: root.label }];
	}
	return [{ label: root.label, href: root.href }, { label: title }];
}
