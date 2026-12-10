import type { PaymentType } from '../types.js';

export const PAYMENT_TYPES = [
	'QR_CODE',
	'UPI',
	'DEBIT_CARD',
	'NET_BANKING'
] as const satisfies readonly PaymentType[];
