import type { StaffRole } from './types.js';

export function roleHome(role: StaffRole | ''): string {
	switch (role) {
		case 'super_admin':
			return '/platform';
		case 'admin':
			return '/console';
		case 'agent':
			return '/dashboard';
		default:
			return '/login';
	}
}

export function roleLabel(role: StaffRole | ''): string {
	switch (role) {
		case 'super_admin':
			return 'Super admin';
		case 'admin':
			return 'Admin';
		case 'agent':
			return 'Agent';
		default:
			return 'Staff';
	}
}
