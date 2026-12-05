export type FormControlProps = {
	label: string;
	description?: string;
	// Defaults to the field name. Pass a page-unique value when several forms
	// on one page share field names.
	id?: string;
};
