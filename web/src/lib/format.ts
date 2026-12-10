// Dates in the formats of the HTML pages, in the browser's time zone.
const day = new Intl.DateTimeFormat('en-US', { month: 'short', day: 'numeric', year: 'numeric' });
const longDay = new Intl.DateTimeFormat('en-US', { month: 'long', day: 'numeric', year: 'numeric' });
const time = new Intl.DateTimeFormat('en-US', { hour: '2-digit', minute: '2-digit', hourCycle: 'h23' });

// formatDay answers "Jan 2, 2006".
export function formatDay(value: string): string {
	return day.format(new Date(value));
}

// formatDayTime answers "Jan 2, 2006 at 15:04".
export function formatDayTime(value: string): string {
	const date = new Date(value);
	return `${day.format(date)} at ${time.format(date)}`;
}

// formatLongDay answers "January 2, 2006".
export function formatLongDay(value: string): string {
	return longDay.format(new Date(value));
}

// Booking times are entered and shown in Asia/Kolkata, which has a fixed
// offset. The API still receives an offset-bearing RFC 3339 timestamp.
const indiaDayTime = new Intl.DateTimeFormat('en-IN', {
	timeZone: 'Asia/Kolkata',
	month: 'short',
	day: 'numeric',
	year: 'numeric',
	hour: '2-digit',
	minute: '2-digit',
	hourCycle: 'h23'
});
const indiaInput = new Intl.DateTimeFormat('en-CA', {
	timeZone: 'Asia/Kolkata',
	year: 'numeric',
	month: '2-digit',
	day: '2-digit',
	hour: '2-digit',
	minute: '2-digit',
	hourCycle: 'h23'
});

// formatIndiaDayTime answers "Jan 2, 2026, 15:04 IST".
export function formatIndiaDayTime(value: string): string {
	return `${indiaDayTime.format(new Date(value))} IST`;
}

// indiaDateTimeInput answers the value of a datetime-local input.
export function indiaDateTimeInput(value: string): string {
	const parts = indiaInput.formatToParts(new Date(value));
	const part = (type: Intl.DateTimeFormatPartTypes) =>
		parts.find((candidate) => candidate.type === type)?.value ?? '';
	return `${part('year')}-${part('month')}-${part('day')}T${part('hour')}:${part('minute')}`;
}

// toIndiaTimestamp turns a datetime-local value into the API timestamp.
export function toIndiaTimestamp(value: string): string {
	return value ? `${value}:00+05:30` : '';
}

// formatFileSize answers a short file size for attachment previews.
export function formatFileSize(bytes: number): string {
	return bytes < 1024 * 1024
		? `${Math.max(1, Math.round(bytes / 1024))} KB`
		: `${(bytes / (1024 * 1024)).toFixed(1)} MB`;
}

const indiaDate = new Intl.DateTimeFormat('en-GB', {
	timeZone: 'Asia/Kolkata',
	day: '2-digit',
	month: '2-digit',
	year: 'numeric'
});
const indiaClock = new Intl.DateTimeFormat('en-IN', {
	timeZone: 'Asia/Kolkata',
	hour: '2-digit',
	minute: '2-digit',
	hour12: true
});

// formatIndiaDate answers "02/01/2027".
export function formatIndiaDate(value: string): string {
	return indiaDate.format(new Date(value));
}

// formatIndiaDateTime answers "02/01/2027, 03:30 pm IST".
export function formatIndiaDateTime(value: string): string {
	const date = new Date(value);
	return `${indiaDate.format(date)}, ${indiaClock.format(date)} IST`;
}

// indiaDateInput answers the date part of a datetime-local value.
export function indiaDateInput(value: string): string {
	return indiaDateTimeInput(value).slice(0, 10);
}

// indiaTimeInput answers the time part of a datetime-local value.
export function indiaTimeInput(value: string): string {
	return indiaDateTimeInput(value).slice(11, 16);
}
