import {
	BOOKING_DRAFT_MAX_AGE_MS,
	BOOKING_DRAFT_PREFIX,
	BOOKING_DRAFT_VERSION
} from './constants/booking.js';

export interface BookingDraft<T> {
	version: typeof BOOKING_DRAFT_VERSION;
	savedAt: string;
	step: number;
	passenger: number;
	data: T;
}

export function bookingDraftStorageKey(key: string | null | undefined): string | null {
	return key ? `${BOOKING_DRAFT_PREFIX}${key}` : null;
}

export function readBookingDraft<T>(storageKey: string | null): BookingDraft<T> | null {
	if (!storageKey || typeof window === 'undefined') return null;
	try {
		const raw = window.localStorage.getItem(storageKey);
		if (!raw) return null;
		const parsed = JSON.parse(raw) as Partial<BookingDraft<T>>;
		if (
			parsed.version !== BOOKING_DRAFT_VERSION ||
			typeof parsed.data !== 'object' ||
			parsed.data === null
		) {
			return null;
		}
		const savedAt = typeof parsed.savedAt === 'string' ? Date.parse(parsed.savedAt) : NaN;
		if (!Number.isFinite(savedAt) || Date.now() - savedAt > BOOKING_DRAFT_MAX_AGE_MS) {
			window.localStorage.removeItem(storageKey);
			return null;
		}
		return {
			version: BOOKING_DRAFT_VERSION,
			savedAt: new Date(savedAt).toISOString(),
			step: typeof parsed.step === 'number' && Number.isFinite(parsed.step) ? parsed.step : 0,
			passenger:
				typeof parsed.passenger === 'number' && Number.isFinite(parsed.passenger)
					? parsed.passenger
					: 0,
			data: parsed.data
		};
	} catch {
		return null;
	}
}

export function writeBookingDraft<T>(
	storageKey: string | null,
	draft: BookingDraft<T>
): boolean {
	if (!storageKey || typeof window === 'undefined') return false;
	try {
		window.localStorage.setItem(storageKey, JSON.stringify(draft));
		return true;
	} catch {
		return false;
	}
}

export function clearBookingDraft(key: string | null | undefined): void {
	const storageKey = bookingDraftStorageKey(key);
	if (!storageKey || typeof window === 'undefined') return;
	try {
		window.localStorage.removeItem(storageKey);
	} catch {
		// Storage can be unavailable; the form still works.
	}
}
