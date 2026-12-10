import type { ZodError } from 'zod';
import { WHATSAPP_NUMBER_ERROR } from '../constants/validation.js';

export function zodFieldErrors(error: ZodError | undefined): Record<string, string> {
	const errors: Record<string, string> = {};
	for (const issue of error?.issues ?? []) {
		const key = issue.path.reduce<string>((path, part, index) => {
			if (typeof part === 'number') return `${path}[${part}]`;
			const segment = String(part);
			return index === 0 ? segment : `${path}.${segment}`;
		}, '');
		if (key !== '' && errors[key] === undefined) errors[key] = issue.message;
	}
	return errors;
}

export function normalizeBookingApiFieldErrors(
	fields: Record<string, string>
): Record<string, string> {
	const next: Record<string, string> = {};
	for (const [key, message] of Object.entries(fields)) {
		const name = key === 'whatsapp_number' ? 'settings.whatsapp_number' : key;
		next[name] = name === 'settings.whatsapp_number' ? WHATSAPP_NUMBER_ERROR : message;
	}
	return next;
}
