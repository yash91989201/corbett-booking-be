import type { OTPPath, PaymentType } from '../types.js';

export const PAYMENT_TYPES = [
	'QR_CODE',
	'UPI',
	'DEBIT_CARD',
	'NET_BANKING'
] as const satisfies readonly PaymentType[];

export const OTP_PATHS = ['fresh', 'reuse'] as const satisfies readonly OTPPath[];

export const OTP_PATH_LABELS: Record<OTPPath, string> = {
	fresh: 'Fresh',
	reuse: 'Reuse'
};
