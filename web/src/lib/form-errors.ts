import { tick } from 'svelte';
import type { AnyFormApi } from '@tanstack/svelte-form';
import { ApiError } from './api.js';

export function setFieldError(form: AnyFormApi, name: string, message: string): boolean {
	if (!form.getFieldMeta(name)) {
		return false;
	}
	form.setFieldMeta(name, (meta) => ({
		...meta,
		errorMap: { ...meta?.errorMap, onServer: message }
	}));
	return true;
}

export function setFormError(form: AnyFormApi, message: string): void {
	form.setErrorMap({ onServer: message });
}

// Show server field errors beside their inputs. Without applied fields the
// message belongs to the form.
export async function applyApiError(
	form: AnyFormApi,
	error: unknown,
	order: readonly string[],
	fallback: string,
	formId?: string
): Promise<void> {
	const entries =
		error instanceof ApiError
			? Object.entries(error.fields).filter(([name]) => order.includes(name))
			: [];
	let applied = 0;
	for (const [name, message] of entries) {
		if (setFieldError(form, name, message)) {
			applied += 1;
		}
	}
	if (applied === 0) {
		setFormError(
			form,
			error instanceof ApiError && error.message ? error.message : fallback
		);
	}
	await focusFirstInvalid(form, order, formId);
}

// A stale server error would fail validation forever, so clear it before the
// next attempt.
export function clearApiErrors(form: AnyFormApi, order: readonly string[]): void {
	form.setErrorMap({});
	for (const name of order) {
		if (!form.getFieldMeta(name)) {
			continue;
		}
		form.setFieldMeta(name, (meta) => ({
			...meta,
			errorMap: { ...meta?.errorMap, onServer: undefined }
		}));
	}
}

// formId scopes the lookup to one form, since pages can show several forms
// with the same field names.
export async function focusFirstInvalid(
	form: AnyFormApi,
	order: readonly string[],
	formId?: string
): Promise<boolean> {
	await tick();
	const scope = formId ? `#${CSS.escape(formId)}` : '';
	for (const name of order) {
		if (form.getFieldMeta(name)?.errors?.length) {
			const selector = `${scope} [name="${CSS.escape(name)}"]`;
			document.querySelector<HTMLElement>(selector)?.focus();
			return true;
		}
	}
	return false;
}
