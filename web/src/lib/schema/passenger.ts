import { z } from 'zod';
import {
	GENDERS,
	ID_TYPES,
	PAX_CATEGORIES,
	TOURIST_TYPES
} from '../constants/passenger.js';
import { idValueSpec } from '../booking.js';
import type { BookingSchemaContext, PassengerFormValue } from './types.js';
import { allowedText, hasText, maxText, requiredText } from './validation.js';

function validateIdValue(
	idType: string,
	nationality: string,
	value: string,
	context: z.RefinementCtx,
	path: (string | number)[]
): void {
	if (!hasText(value)) return;
	const spec = idValueSpec(idType, nationality);
	if (!spec) return;
	if (!spec.pattern.test(value.trim())) {
		context.addIssue({ code: 'custom', path, message: spec.error });
	}
}

function addChildrenIssue(passengers: PassengerFormValue[], context: z.RefinementCtx): void {
	if (passengers.filter((passenger) => passenger.pax_category === 'children').length > 4) {
		context.addIssue({
			code: 'custom',
			path: ['pax_count', 'children'],
			message: 'Children cannot exceed 4.'
		});
	}
}

export function createPassengerSchemas(context: BookingSchemaContext) {
	const passengerName = requiredText('Enter the passenger name.').pipe(
		maxText('Use 200 characters or fewer.')
	);

	const passengerSchema = z
		.object({
			name: passengerName,
			gender: allowedText(GENDERS, 'Select a gender.'),
			birth_year: z.string().refine(
				(value) => {
					const year = Number(value);
					return (
						value.trim() !== '' &&
						Number.isInteger(year) &&
						year >= 1900 &&
						year <= context.currentYear
					);
				},
				{ message: `Enter a year between 1900 and ${context.currentYear}.` }
			),
			pax_category: allowedText(PAX_CATEGORIES, 'Select a category.'),
			tourist_type: allowedText(TOURIST_TYPES, 'Select a tourist type.'),
			nationality: requiredText('Select a nationality.'),
			id_type: allowedText(ID_TYPES, 'Select an ID type.'),
			id_value: context.requireIdValue ? requiredText('Enter the ID value.') : z.string()
		})
		.superRefine((value, refinement) => {
			const year = Number(value.birth_year);
			if (Number.isInteger(year)) {
				const age = context.currentYear - year;
				if (value.pax_category === 'senior_citizen' && age < 60) {
					refinement.addIssue({
						code: 'custom',
						path: ['pax_category'],
						message: 'Senior citizen needs age 60 or above.'
					});
				}
			}
			if (
				value.nationality !== '' &&
				value.nationality !== 'India' &&
				value.id_type !== 'PASSPORT'
			) {
				refinement.addIssue({
					code: 'custom',
					path: ['id_type'],
					message: 'Use Passport for a non-Indian nationality.'
				});
			}
			validateIdValue(value.id_type, value.nationality, value.id_value, refinement, ['id_value']);
		});

	const passengerGate = z.object({
		name: requiredText('Enter the passenger name.'),
		gender: requiredText('Select a gender.'),
		birth_year: requiredText(`Enter a year between 1900 and ${context.currentYear}.`),
		pax_category: requiredText('Select a category.'),
		tourist_type: requiredText('Select a tourist type.'),
		nationality: requiredText('Select a nationality.'),
		id_type: requiredText('Select an ID type.'),
		id_value: context.requireIdValue ? requiredText('Enter the ID value.') : z.string()
	});

	const passengersArray = z
		.array(passengerSchema)
		.min(1, { message: 'Add at least one passenger.' })
		.max(6, { message: 'A booking can have at most 6 passengers.' });

	const passengersStep = z
		.object({ passengers: passengersArray })
		.superRefine((value, refinement) => addChildrenIssue(value.passengers, refinement));

	return { addChildrenIssue, passengerGate, passengersArray, passengersStep };
}

export function idValueFieldError(
	idType: string,
	nationality: string,
	value: string
): string | undefined {
	const result = z
		.string()
		.superRefine((_, refinement) => {
			validateIdValue(idType, nationality, value, refinement, []);
		})
		.safeParse(value);
	return result.success ? undefined : result.error.issues[0]?.message;
}

// A create-time passenger image must be a bounded JPEG or PNG.
export function documentFileError(file: File): string | undefined {
	const result = z
		.instanceof(File)
		.superRefine((value, refinement) => {
			if (value.type !== 'image/jpeg' && value.type !== 'image/png') {
				refinement.addIssue({ code: 'custom', message: 'Choose a JPEG or PNG image.' });
			} else if (value.size < 30 * 1024 || value.size > 2 * 1024 * 1024) {
				refinement.addIssue({
					code: 'custom',
					message: 'Image must be between 30 KB and 2 MB.'
				});
			}
		})
		.safeParse(file);
	return result.success ? undefined : result.error.issues[0]?.message;
}
