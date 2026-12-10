export const FIELD_ORDER = [
	'name',
	'booking_type',
	'scheduled_at',
	'agent_id',
	'check_in',
	'check_out',
	'room_count',
	'stay_id',
	'room_id',
	'settings.whatsapp_number',
	'settings.payment_type',
	'settings.otp_path',
	'settings.phase_2_accelerator',
	'settings.qr_zoom',
	'settings.booking_alert_minutes',
	'settings.ensure_opened_minutes'
] as const;

export const ROSTER_FIELDS = [
	'name',
	'gender',
	'birth_year',
	'pax_category',
	'tourist_type',
	'nationality',
	'id_type',
	'id_value'
] as const;
