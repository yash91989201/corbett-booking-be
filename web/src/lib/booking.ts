// Labels and small helpers shared by the booking screens.
import type {
	BookingStatus,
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

export function canEditBooking(status: BookingStatus): boolean {
	return status === 'CREATED';
}
