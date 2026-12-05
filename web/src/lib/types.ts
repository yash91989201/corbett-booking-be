// JSON shapes of the API under /api/v1.

export type StaffRole = 'super_admin' | 'admin' | 'agent';

export interface User {
	id: string;
	email: string;
	name: string;
	password_set: boolean;
	role: StaffRole | '';
	whatsapp_number: string | null;
	must_change_password: boolean;
	created_at: string;
}

export interface Account {
	user: User;
}

export interface Meta {
	name: string;
	support_email: string;
}

export interface CSRFToken {
	token: string;
}

// The answer of a cookie sign-in: the session lives in the HttpOnly
// session_token cookie, never in the body.
export interface CookieSession {
	expires_at: string;
	user: User;
}

export interface List<T> {
	items: T[];
}

export interface StaffAccount {
	id: string;
	email: string;
	name: string;
	role: StaffRole;
	whatsapp_number: string | null;
	must_change_password: boolean;
	created_at: string;
	updated_at: string;
}

export interface StaffAccountAnswer {
	account: StaffAccount;
}
