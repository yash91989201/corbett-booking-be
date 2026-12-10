// Labels and small helpers shared by the booking screens.
import type {
	BookingStatus,
	BookingType,
	Gender,
	IDType,
	PaxCategory,
	PaxCounts,
	PaymentType,
	TouristType
} from './types.js';

export const bookingStatusLabels: Record<BookingStatus, string> = {
	CREATED: 'Created',
	STARTED: 'Started',
	BOOKING: 'Booking',
	FAILED: 'Failed',
	PERMIT: 'Permit'
};

export const bookingTypeLabels: Record<BookingType, string> = {
	indian: 'Indian',
	foreigner: 'Foreigner'
};

export const paxCategoryLabels: Record<PaxCategory, string> = {
	indian: 'Indian',
	foreigner: 'Foreigner',
	senior_citizen: 'Senior citizen',
	student: 'Student',
	children: 'Children'
};

export const genderLabels: Record<Gender, string> = {
	MALE: 'Male',
	FEMALE: 'Female',
	OTHERS: 'Others'
};

export const touristTypeLabels: Record<TouristType, string> = {
	INDIA_SAARC_OCI: 'India / SAARC / OCI',
	FOREIGNER: 'Foreigner',
	STUDENT: 'Student'
};

export const idTypeLabels: Record<IDType, string> = {
	AADHAAR: 'Aadhaar',
	PASSPORT: 'Passport',
	PAN_CARD: 'PAN card'
};

export interface IDValueSpec {
	maxLength: number;
	placeholder: string;
	hint: string;
	error: string;
	pattern: RegExp;
	inputMode: 'numeric' | 'text';
}

// Aadhaar is intentionally limited to a masked last-four reference by the API;
// the full 12-digit number is never accepted.
export function idValueSpec(idType: string, nationality: string): IDValueSpec | null {
	switch (idType) {
		case 'AADHAAR':
			return {
				maxLength: 4,
				placeholder: 'Last 4 digits (e.g. 1234)',
				hint: 'Only the last 4 Aadhaar digits are accepted; never enter the full 12-digit number.',
				error: 'Enter the last 4 Aadhaar digits.',
				pattern: /^[0-9]{4}$/,
				inputMode: 'numeric'
			};
		case 'PAN_CARD':
			return {
				maxLength: 10,
				placeholder: 'ABCDE1234F',
				hint: 'PAN format: 5 letters, 4 digits, then 1 letter.',
				error: 'Use PAN format ABCDE1234F.',
				pattern: /^[A-Z]{5}[0-9]{4}[A-Z]$/,
				inputMode: 'text'
			};
		case 'PASSPORT':
			if (nationality === '' || nationality === 'India') {
				return {
					maxLength: 8,
					placeholder: 'A1234567',
					hint: 'Indian passport: 1 letter followed by 7 digits.',
					error: 'Use an Indian passport number such as A1234567.',
					pattern: /^[A-Z][0-9]{7}$/,
					inputMode: 'text'
				};
			}
			return {
				maxLength: 15,
				placeholder: 'X1234567',
				hint: 'Foreign passports: 5–15 letters or digits.',
				error: 'Use 5–15 letters or digits.',
				pattern: /^[A-Z0-9]{5,15}$/,
				inputMode: 'text'
			};
		default:
			return null;
	}
}

export function normalizeIdValue(idType: string, value: string): string {
	if (idType === 'AADHAAR') return value.replace(/\D/g, '');
	if (idType === 'PAN_CARD' || idType === 'PASSPORT') return value.toUpperCase();
	return value;
}

export const paymentTypeLabels: Record<PaymentType, string> = {
	QR_CODE: 'QR code',
	UPI: 'UPI',
	DEBIT_CARD: 'Debit card',
	NET_BANKING: 'Net banking'
};

export function formatPaise(amount: number): string {
	return new Intl.NumberFormat('en-IN', {
		style: 'currency',
		currency: 'INR',
		maximumFractionDigits: 2
	}).format(amount / 100);
}

export function countPassengers(passengers: { pax_category: PaxCategory }[]): PaxCounts {
	const counts: PaxCounts = {
		indian: 0,
		foreigner: 0,
		senior_citizen: 0,
		student: 0,
		children: 0
	};
	for (const passenger of passengers) {
		counts[passenger.pax_category] += 1;
	}
	return counts;
}

export function requiredRoomCount(paxCount: number): number {
	return Math.min(3, Math.max(1, Math.ceil(paxCount / 2)));
}

export function canEditBooking(status: BookingStatus): boolean {
	return status === 'CREATED';
}
