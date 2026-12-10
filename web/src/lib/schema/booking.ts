import { z } from 'zod';
import { requiredRoomCount } from '../booking.js';
import { LOCAL_DATE_TIME_PATTERN } from '../constants/validation.js';
import { createPassengerSchemas } from './passenger.js';
import { createSettingsSchemas, validateTriggerWindow } from './settings.js';
import { createStaySchemas } from './stay.js';
import type { BookingSchemaContext } from './types.js';
import { maxText, requiredText } from './validation.js';

export function createBookingSchemas(context: BookingSchemaContext) {
	const bookingName = requiredText('Enter a booking name.').pipe(
		maxText('Use 200 characters or fewer.')
	);

	const scheduledAt = z
		.string()
		.refine((value) => value !== '', { message: 'Set both the date and time.' })
		.refine((value) => LOCAL_DATE_TIME_PATTERN.test(value), {
			message: 'Choose a valid date and time.'
		});

	const bookingType = context.requireBookingType
		? z.enum(['indian', 'foreigner'], { message: 'Choose a booking type.' })
		: z.string();

	const bookingStep = z.object({
		name: bookingName,
		agent_id: requiredText('Select an agent.'),
		scheduled_at: scheduledAt,
		booking_type: bookingType
	});

	const bookingGate = z.object({
		name: requiredText('Enter a booking name.'),
		agent_id: requiredText('Select an agent.'),
		scheduled_at: z.string().refine((value) => value.trim() !== '', {
			message: 'Set both the date and time.'
		}),
		booking_type: bookingType
	});

	const { stayGate, stayShape, stayStep, refineStay } = createStaySchemas(context);
	const {
		addChildrenIssue,
		passengerGate,
		passengersArray,
		passengersStep
	} = createPassengerSchemas(context);
	const { settingsSchema } = createSettingsSchemas();
	const settingsStep = z
		.object({
			scheduled_at: scheduledAt,
			settings: settingsSchema
		})
		.superRefine((value, refinement) => {
			validateTriggerWindow(
				value.scheduled_at,
				value.settings.auto_trigger_start_at,
				value.settings.auto_trigger_end_at,
				refinement
			);
		});

	const passengersGate = z.object({
		passengers: z.array(passengerGate).min(1, { message: 'Add at least one passenger.' }).max(6)
	});

	const fullSchema = z
		.object({
			name: bookingName,
			agent_id: requiredText('Select an agent.'),
			scheduled_at: scheduledAt,
			booking_type: bookingType,
			...stayShape,
			passengers: passengersArray,
			settings: settingsSchema
		})
		.superRefine((value, refinement) => {
			refineStay(value, refinement);
			addChildrenIssue(value.passengers, refinement);
			validateTriggerWindow(
				value.scheduled_at,
				value.settings.auto_trigger_start_at,
				value.settings.auto_trigger_end_at,
				refinement
			);
			const rooms = Number(value.room_count);
			if (Number.isInteger(rooms) && rooms < requiredRoomCount(value.passengers.length)) {
				refinement.addIssue({
					code: 'custom',
					path: ['room_count'],
					message: 'Increase the rooms for the current passenger count.'
				});
			}
		});

	return {
		stepSchemas: [bookingStep, stayStep, passengersStep, settingsStep] as const,
		gates: {
			booking: bookingGate,
			stay: stayGate,
			passengers: passengersGate
		},
		full: fullSchema
	};
}
