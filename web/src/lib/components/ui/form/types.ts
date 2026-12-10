import type { Snippet } from 'svelte';

export type FormControlProps = {
	label: string;
	description?: string;
	hint?: Snippet;
	// Defaults to the field name. Pass a page-unique value when several forms
	// on one page share field names.
	id?: string;
};
