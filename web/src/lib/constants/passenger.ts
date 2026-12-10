import type { Gender, IDType, PaxCategory, TouristType } from '../types.js';

export const GENDERS = ['MALE', 'FEMALE', 'OTHERS'] as const satisfies readonly Gender[];
export const PAX_CATEGORIES = [
	'indian',
	'foreigner',
	'senior_citizen',
	'student',
	'children'
] as const satisfies readonly PaxCategory[];
export const TOURIST_TYPES = [
	'INDIA_SAARC_OCI',
	'FOREIGNER',
	'STUDENT'
] as const satisfies readonly TouristType[];
export const ID_TYPES = [
	'AADHAAR',
	'PASSPORT',
	'PAN_CARD'
] as const satisfies readonly IDType[];
