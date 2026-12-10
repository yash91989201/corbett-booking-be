// JSON shapes of the API under /api/v1.

export type StaffRole = 'super_admin' | 'admin' | 'agent';

export interface User {
	id: string;
	email: string;
	name: string;
	password_set: boolean;
	role: StaffRole | '';
	whatsapp_number: string | null;
	must_change_password: boolean;
	created_at: string;
}

export interface Account {
	user: User;
}

export interface Meta {
	name: string;
	support_email: string;
}

export interface CSRFToken {
	token: string;
}

// The answer of a cookie sign-in: the session lives in the HttpOnly
// session_token cookie, never in the body.
export interface CookieSession {
	expires_at: string;
	user: User;
}

export interface List<T> {
	items: T[];
}

export interface StaffAccount {
	id: string;
	email: string;
	name: string;
	role: StaffRole;
	whatsapp_number: string | null;
	must_change_password: boolean;
	created_at: string;
	updated_at: string;
}

export interface StaffAccountAnswer {
	account: StaffAccount;
}

export type BookingStatus = 'CREATED' | 'STARTED' | 'BOOKING' | 'FAILED' | 'PERMIT' | 'TEST_COMPLETED';
export type BookingKind = 'REAL' | 'TEST';
export type BookingType = 'indian' | 'foreigner';
export type Gender = 'MALE' | 'FEMALE' | 'OTHERS';
export type TouristType = 'INDIA_SAARC_OCI' | 'FOREIGNER' | 'STUDENT';
export type PaxCategory = 'indian' | 'foreigner' | 'senior_citizen' | 'student' | 'children';
export type IDType = 'AADHAAR' | 'PASSPORT' | 'PAN_CARD';
export type PaymentType = 'QR_CODE' | 'UPI' | 'DEBIT_CARD' | 'NET_BANKING';
export type OTPPath = 'fresh' | 'reuse';
export type DocumentSide = 'FRONT' | 'BACK';

export interface BookingSettings {
	whatsapp_number?: string;
	payment_type?: PaymentType;
	phase_2_accelerator?: number;
	auto_trigger_start_at?: string;
	auto_trigger_end_at?: string;
	qr_zoom?: number;
	booking_alert_minutes?: number;
	otp_path?: OTPPath;
}

export interface BookingDetails {
	check_in: string;
	check_out: string;
	room_count: number;
	room_id: string;
	stay_id: string;
	stay_name: string;
	room_name: string;
	stay_archived: boolean;
	room_archived: boolean;
}

// Write shape for the stay selection step; the server resolves names.
export interface BookingDetailsWrite {
	check_in: string;
	check_out: string;
	room_count: number;
	stay_id: string;
	room_id: string;
}

export interface Room {
	id: string;
	stay_id: string;
	name: string;
	archived_at: string | null;
}

export interface Stay {
	id: string;
	name: string;
	archived_at: string | null;
	rooms: Room[];
}

export interface CatalogList {
	items: Stay[];
}

export interface CatalogStayResponse {
	stay: Stay;
}

export interface CatalogRoomResponse {
	room: Room;
}

export interface PaxCounts {
	indian: number;
	foreigner: number;
	senior_citizen: number;
	student: number;
	children: number;
}

export interface PassengerInput {
	id?: string;
	position: number;
	name: string;
	gender: Gender;
	age: number;
	pax_category: PaxCategory;
	tourist_type: TouristType;
	nationality: string;
	id_type: IDType;
	id_value?: string | null;
}

export interface PassengerDocuments {
	front: boolean;
	back: boolean;
}

export interface PassengerSummary {
	id: string;
	position: number;
	name: string;
	gender: Gender;
	age: number;
	pax_category: PaxCategory;
	tourist_type: TouristType;
	nationality: string;
	id_type: IDType;
	documents: PassengerDocuments;
}

export interface BookingResult {
	redirect_url: string;
	permit_pdf_url: string;
	amount_paise: number;
	created_at: string;
}

export interface BookingSummary {
	id: string;
	name: string;
	booking_type: BookingType | null;
	agent_id: string | null;
	status: BookingStatus;
	kind: BookingKind;
	scheduled_at: string;
	config_revision?: number;
}

export interface BookingDetail {
	id: string;
	name: string;
	booking_type: BookingType | null;
	agent_id: string | null;
	status: BookingStatus;
	scheduled_at: string;
	kind: BookingKind;
	settings: BookingSettings;
	details: BookingDetails;
	pax_count: PaxCounts;
	passengers: PassengerSummary[];
	agent_feedback: string | null;
	config_revision: number;
	created_at: string;
	updated_at: string;
	result?: BookingResult | null;
}

export interface BookingList {
	items: BookingSummary[];
	next_cursor: string | null;
}

export interface BookingResponse {
	booking: BookingDetail;
}

export interface BookingOptions {
	nationalities: string[];
	otp_paths: OTPPath[];
}

export interface BookingWrite {
	name: string;
	booking_type?: BookingType;
	agent_id: string;
	scheduled_at: string;
	settings: BookingSettings;
	details: BookingDetailsWrite;
	pax_count: PaxCounts;
	passengers: PassengerInput[];
}

export interface BookingUpdate extends Partial<BookingWrite> {
	expected_revision: number;
}

export interface BookingChangeField {
	field: string;
	operation: 'create' | 'update' | 'delete' | 'clear';
	passenger_id?: string;
	old_name?: string | null;
	new_name?: string | null;
}

export interface BookingChangeEvent {
	id: number;
	actor_id: string;
	actor_role: StaffRole;
	occurred_at: string;
	changes: BookingChangeField[];
}

export interface BookingChangeList {
	items: BookingChangeEvent[];
	next_cursor: string | null;
}

export interface BookingRunLog {
	id: number;
	event_id: string;
	phase: string;
	step: string;
	outcome: string;
	duration_ms: number;
	created_at: string;
}

export interface BookingRunLogList {
	items: BookingRunLog[];
	next_cursor: string | null;
}

export interface PassengerIdentity {
	id_type: IDType;
	id_value: string | null;
}
