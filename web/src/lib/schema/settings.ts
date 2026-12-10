import { z } from 'zod';
import { TRIGGER_WINDOW_MINUTES } from '../constants/booking.js';
import { OTP_PATHS, PAYMENT_TYPES } from '../constants/settings.js';
import { LOCAL_DATE_TIME_PATTERN } from '../constants/validation.js';
import {
	emptyOrAllowedText,
	optionalNumber,
	whatsappNumberSchema
} from './validation.js';

function timeMinutes(value: string): number | null {
	const match = /^(\d{2}):(\d{2})$/.exec(value);
	if (!match) return null;
	const hours = Number(match[1]);
	const minutes = Number(match[2]);
	if (hours > 23 || minutes > 59) return null;
	return hours * 60 + minutes;
}

export function validateTriggerWindow(
	scheduledAt: string,
	start: string,
	end: string,
	refinement: z.RefinementCtx
): void {
	if (!LOCAL_DATE_TIME_PATTERN.test(scheduledAt)) return;
	if (start === '' || end === '') return;

	const scheduled = timeMinutes(scheduledAt.slice(11, 16));
	const startTime = timeMinutes(start.slice(11, 16));
	const endTime = timeMinutes(end.slice(11, 16));
	if (scheduled === null || startTime === null || endTime === null) return;

	if (startTime < scheduled - TRIGGER_WINDOW_MINUTES || startTime > scheduled) {
		refinement.addIssue({
			code: 'custom',
			path: ['settings', 'auto_trigger_start_at'],
			message: `Start must be within ${TRIGGER_WINDOW_MINUTES} minutes before the scheduled time.`
		});
	}
	if (endTime < scheduled || endTime > scheduled + TRIGGER_WINDOW_MINUTES) {
		refinement.addIssue({
			code: 'custom',
			path: ['settings', 'auto_trigger_end_at'],
			message: `End must be within ${TRIGGER_WINDOW_MINUTES} minutes after the scheduled time.`
		});
	}
}

export function createSettingsSchemas() {
	const settingsSchema = z
		.object({
			whatsapp_number: whatsappNumberSchema,
			payment_type: emptyOrAllowedText(PAYMENT_TYPES, 'Select a valid payment type.'),
			phase_2_accelerator: optionalNumber(1.1, 2, 'Enter a value between 1.10 and 2.00.'),
			qr_zoom: z.string(),
			booking_alert_minutes: optionalNumber(
				0,
				Number.MAX_SAFE_INTEGER,
				'Enter 0 or more minutes.',
				true
			),
			auto_trigger_start_at: z.string(),
			auto_trigger_end_at: z.string(),
			otp_path: emptyOrAllowedText(OTP_PATHS, 'Choose a verification mode.')
		})
		.superRefine((value, refinement) => {
			const start = value.auto_trigger_start_at;
			const end = value.auto_trigger_end_at;
			if (start === '' && end === '') return;
			if (start === '' || end === '') {
				refinement.addIssue({
					code: 'custom',
					path: ['auto_trigger_start_at'],
					message: 'Set both trigger times.'
				});
				return;
			}
			if (!LOCAL_DATE_TIME_PATTERN.test(start)) {
				refinement.addIssue({
					code: 'custom',
					path: ['auto_trigger_start_at'],
					message: 'Choose a valid trigger start time.'
				});
			}
			if (!LOCAL_DATE_TIME_PATTERN.test(end)) {
				refinement.addIssue({
					code: 'custom',
					path: ['auto_trigger_end_at'],
					message: 'Choose a valid trigger end time.'
				});
			}
			if (LOCAL_DATE_TIME_PATTERN.test(start) && LOCAL_DATE_TIME_PATTERN.test(end) && end <= start) {
				refinement.addIssue({
					code: 'custom',
					path: ['auto_trigger_end_at'],
					message: 'End must be after the start.'
				});
			}
			if (value.payment_type === 'QR_CODE' && value.qr_zoom.trim() !== '') {
				const zoom = Number(value.qr_zoom);
				if (!Number.isFinite(zoom) || zoom < 1.1 || zoom > 2) {
					refinement.addIssue({
						code: 'custom',
						path: ['qr_zoom'],
						message: 'Enter a value between 1.1 and 2.0.'
					});
				}
			}
		});

	return { settingsSchema };
}
