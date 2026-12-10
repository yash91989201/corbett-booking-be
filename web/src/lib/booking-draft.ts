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

// Selected passport, PAN, or Aadhaar images are binary, so they live in
// IndexedDB beside the draft key while the form text stays in localStorage.
const DRAFT_IMAGE_DATABASE = 'corbett-booking-draft-images';
const DRAFT_IMAGE_STORE = 'images';

export type DraftImageSide = 'front' | 'back';

export interface DraftImage {
	index: number;
	side: DraftImageSide;
	file: File;
}

interface DraftImageRecord {
	id: string;
	blob: Blob;
	name: string;
	type: string;
	lastModified: number;
	index: number;
	side: DraftImageSide;
}

function imageRange(draftKey: string): IDBKeyRange {
	return IDBKeyRange.bound(`${draftKey}|`, `${draftKey}|\uffff`);
}

function openDraftImageDatabase(): Promise<IDBDatabase> {
	return new Promise((resolve, reject) => {
		const request = indexedDB.open(DRAFT_IMAGE_DATABASE, 1);
		request.onupgradeneeded = () => {
			if (!request.result.objectStoreNames.contains(DRAFT_IMAGE_STORE)) {
				request.result.createObjectStore(DRAFT_IMAGE_STORE, { keyPath: 'id' });
			}
		};
		request.onsuccess = () => resolve(request.result);
		request.onerror = () => reject(request.error);
	});
}

// readDraftImages returns the stored images for one draft, keyed by the saved
// roster index. An unavailable store is treated as no images.
export async function readDraftImages(draftKey: string): Promise<DraftImage[]> {
	if (typeof indexedDB === 'undefined') return [];
	try {
		const database = await openDraftImageDatabase();
		try {
			return await new Promise<DraftImage[]>((resolve, reject) => {
				const request = database
					.transaction(DRAFT_IMAGE_STORE, 'readonly')
					.objectStore(DRAFT_IMAGE_STORE)
					.getAll(imageRange(draftKey));
				request.onsuccess = () => {
					resolve(
						(request.result as DraftImageRecord[]).map((record) => ({
							index: record.index,
							side: record.side,
							file: new File([record.blob], record.name, {
								type: record.type,
								lastModified: record.lastModified
							})
						}))
					);
				};
				request.onerror = () => reject(request.error);
			});
		} finally {
			database.close();
		}
	} catch {
		return [];
	}
}

// writeDraftImages replaces every stored image for one draft.
export async function writeDraftImages(
	draftKey: string,
	images: DraftImage[]
): Promise<void> {
	if (typeof indexedDB === 'undefined') return;
	try {
		const database = await openDraftImageDatabase();
		try {
			await new Promise<void>((resolve, reject) => {
				const transaction = database.transaction(DRAFT_IMAGE_STORE, 'readwrite');
				const store = transaction.objectStore(DRAFT_IMAGE_STORE);
				store.delete(imageRange(draftKey));
				for (const image of images) {
					store.put({
						id: `${draftKey}|${image.index}|${image.side}`,
						blob: image.file,
						name: image.file.name,
						type: image.file.type,
						lastModified: image.file.lastModified,
						index: image.index,
						side: image.side
					} satisfies DraftImageRecord);
				}
				transaction.oncomplete = () => resolve();
				transaction.onerror = () => reject(transaction.error);
				transaction.onabort = () => reject(transaction.error);
			});
		} finally {
			database.close();
		}
	} catch {
		// Image persistence is best effort; the text draft still works.
	}
}

export async function clearDraftImages(draftKey: string): Promise<void> {
	if (typeof indexedDB === 'undefined') return;
	try {
		const database = await openDraftImageDatabase();
		try {
			await new Promise<void>((resolve, reject) => {
				const transaction = database.transaction(DRAFT_IMAGE_STORE, 'readwrite');
				transaction.objectStore(DRAFT_IMAGE_STORE).delete(imageRange(draftKey));
				transaction.oncomplete = () => resolve();
				transaction.onerror = () => reject(transaction.error);
				transaction.onabort = () => reject(transaction.error);
			});
		} finally {
			database.close();
		}
	} catch {
		// Storage can be unavailable; the form still works.
	}
}
