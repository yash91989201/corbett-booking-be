import { z } from 'zod';
import { LOCAL_DATE_PATTERN } from '../constants/validation.js';
import type { BookingSchemaContext } from './types.js';
import { maxText, requiredText } from './validation.js';

export function createStaySchemas(context: BookingSchemaContext) {
	const stayName = requiredText('Enter the stay name.').pipe(
		maxText('Use 200 characters or fewer.')
	);
	const roomName = requiredText('Enter the room name.').pipe(
		maxText('Use 200 characters or fewer.')
	);

	const checkIn = z
		.string()
		.refine((value) => value !== '', { message: 'Select a check-in date.' })
		.refine((value) => LOCAL_DATE_PATTERN.test(value), { message: 'Choose a valid date.' });
	const checkOut = z
		.string()
		.refine((value) => value !== '', { message: 'Select a check-out date.' })
		.refine((value) => LOCAL_DATE_PATTERN.test(value), { message: 'Choose a valid date.' });

	const roomCount = z
		.string()
		.refine((value) => value !== '', { message: 'Select the number of rooms.' })
		.refine((value) => /^[1-3]$/.test(value), { message: 'Choose between 1 and 3 rooms.' });

	const stayShape = {
		check_in: checkIn,
		check_out: checkOut,
		room_count: roomCount,
		stay_name: stayName,
		room_name: roomName
	};

	const refineStay = (
		value: { check_in: string; check_out: string },
		refinement: z.RefinementCtx
	): void => {
		const { check_in, check_out } = value;
		if (check_in !== '' && LOCAL_DATE_PATTERN.test(check_in)) {
			if (check_in < context.today) {
				refinement.addIssue({
					code: 'custom',
					path: ['check_in'],
					message: 'Choose today or later.'
				});
			} else if (check_in > context.maxStayDate) {
				refinement.addIssue({
					code: 'custom',
					path: ['check_in'],
					message: 'Choose a date within one year.'
				});
			}
		}
		if (check_out !== '' && LOCAL_DATE_PATTERN.test(check_out)) {
			if (check_out < context.today) {
				refinement.addIssue({
					code: 'custom',
					path: ['check_out'],
					message: 'Choose today or later.'
				});
			} else if (check_out > context.maxStayDate) {
				refinement.addIssue({
					code: 'custom',
					path: ['check_out'],
					message: 'Choose a date within one year.'
				});
			} else if (
				LOCAL_DATE_PATTERN.test(check_in) &&
				check_in !== '' &&
				check_out <= check_in
			) {
				refinement.addIssue({
					code: 'custom',
					path: ['check_out'],
					message: 'Check-out must be after check-in.'
				});
			} else if (LOCAL_DATE_PATTERN.test(check_in) && check_in !== '') {
				const nights = Math.round(
					(Date.parse(`${check_out}T00:00:00Z`) - Date.parse(`${check_in}T00:00:00Z`)) /
						86_400_000
				);
				if (nights > 3) {
					refinement.addIssue({
						code: 'custom',
						path: ['check_out'],
						message: 'Stay can be at most 3 nights.'
					});
				}
			}
		}
	};

	const stayStep = z.object(stayShape).superRefine((value, refinement) => {
		refineStay(value, refinement);
	});

	const stayGate = z.object({
		check_in: requiredText('Select a check-in date.'),
		check_out: requiredText('Select a check-out date.'),
		room_count: requiredText('Select the number of rooms.'),
		stay_name: requiredText('Enter the stay name.'),
		room_name: requiredText('Enter the room name.')
	});

	return { refineStay, stayGate, stayShape, stayStep };
}
