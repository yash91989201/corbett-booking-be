import { z } from 'zod';
import {
	MAX_TEXT_LENGTH,
	WHATSAPP_NUMBER_ERROR
} from '../constants/validation.js';

export function hasText(value: string): boolean {
	return value.trim() !== '';
}

function validWhatsApp(value: string): boolean {
	const raw = value.trim();
	if (raw === '') return true;
	let digits = '';
	for (const character of raw) {
		if (character >= '0' && character <= '9') digits += character;
		else if (
			character === '+' ||
			character === ' ' ||
			character === '-' ||
			character === '(' ||
			character === ')' ||
			character === '.'
		)
			continue;
		else return false;
	}
	return digits.length >= 8 && digits.length <= 15 && !digits.startsWith('0');
}

export const whatsappNumberSchema = z.string().refine(validWhatsApp, {
	message: WHATSAPP_NUMBER_ERROR
});

export function optionalNumber(
	min: number,
	max: number,
	message: string,
	integer = false
): z.ZodType<string> {
	return z.string().refine(
		(value) => {
			if (value.trim() === '') return true;
			const number = Number(value);
			return (
				Number.isFinite(number) &&
				number >= min &&
				number <= max &&
				(!integer || Number.isInteger(number))
			);
		},
		{ message }
	);
}

export function requiredText(message: string): z.ZodType<string> {
	return z.string().refine(hasText, { message });
}

export function allowedText(values: readonly string[], message: string): z.ZodType<string> {
	return z.string().refine((value) => values.includes(value), { message });
}

export function emptyOrAllowedText(
	values: readonly string[],
	message: string
): z.ZodType<string> {
	return z.string().refine((value) => value === '' || values.includes(value), { message });
}

export function maxText(message: string, max = MAX_TEXT_LENGTH) {
	return z.string().refine((value) => [...value.trim()].length <= max, { message });
}
