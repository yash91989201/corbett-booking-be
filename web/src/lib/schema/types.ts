export interface BookingSchemaContext {
	currentYear: number;
	today: string;
	maxStayDate: string;
	requireBookingType: boolean;
	requireIdValue: boolean;
	requireEnsureOpened: boolean;
}

export interface PassengerFormValue {
	name: string;
	gender: string;
	birth_year: string;
	pax_category: string;
	tourist_type: string;
	nationality: string;
	id_type: string;
	id_value: string;
}
