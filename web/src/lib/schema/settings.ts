import { z } from 'zod';
import { OTP_PATHS, PAYMENT_TYPES } from '../constants/settings.js';
import {
	emptyOrAllowedText,
	optionalNumber,
	whatsappNumberSchema
} from './validation.js';

export function createSettingsSchemas(options?: { requireEnsureOpened?: boolean }) {
	const requireEnsureOpened = options?.requireEnsureOpened ?? false;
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
			ensure_opened_minutes: optionalNumber(
				1,
				Number.MAX_SAFE_INTEGER,
				'Enter 1 or more minutes.',
				true
			),
			otp_path: emptyOrAllowedText(OTP_PATHS, 'Choose a verification mode.')
		})
		.superRefine((value, refinement) => {
			if (requireEnsureOpened && value.ensure_opened_minutes.trim() === '') {
				refinement.addIssue({
					code: 'custom',
					path: ['ensure_opened_minutes'],
					message: 'Enter 1 or more minutes.'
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
