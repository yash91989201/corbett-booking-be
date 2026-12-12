<script lang="ts">
	import type { Snippet } from 'svelte';
	import BedDoubleIcon from '@lucide/svelte/icons/bed-double';
	import CalendarDaysIcon from '@lucide/svelte/icons/calendar-days';
	import PencilIcon from '@lucide/svelte/icons/pencil';
	import SlidersHorizontalIcon from '@lucide/svelte/icons/sliders-horizontal';
	import UsersIcon from '@lucide/svelte/icons/users';
	import {
		bookingTypeLabels,
		genderLabels,
		idTypeLabels,
		paxCategoryLabels,
		paymentTypeLabels,
		touristTypeLabels
	} from '#lib/booking.js';
	import { formatIndiaDayTime } from '#lib/format.js';
	import { OTP_PATH_LABELS } from '#lib/constants/settings.js';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import type { BookingDetail, PassengerSummary } from '#lib/types.js';

	let {
		booking,
		agentName,
		editHref = null,
		passengerActions
	}: {
		booking: BookingDetail;
		agentName?: string | null;
		editHref?: string | null;
		passengerActions?: Snippet<[PassengerSummary]>;
	} = $props();

	const dayFormat = new Intl.DateTimeFormat('en-IN', {
		day: 'numeric',
		month: 'short',
		year: 'numeric'
	});

	// Stay dates are local calendar days, so parse them at local midnight.
	function parseStayDate(value: string): Date | null {
		if (!/^\d{4}-\d{2}-\d{2}$/.test(value)) {
			return null;
		}
		const date = new Date(`${value}T00:00:00`);
		return Number.isNaN(date.getTime()) ? null : date;
	}

	const stay = $derived.by(() => {
		const checkIn = parseStayDate(booking.details.check_in);
		const checkOut = parseStayDate(booking.details.check_out);
		const nights =
			checkIn && checkOut
				? Math.round((checkOut.getTime() - checkIn.getTime()) / 86_400_000)
				: null;
		return { checkIn, checkOut, nights };
	});

	const stayDatesLabel = $derived(
		`${stay.checkIn ? dayFormat.format(stay.checkIn) : booking.details.check_in} – ${
			stay.checkOut ? dayFormat.format(stay.checkOut) : booking.details.check_out
		}`
	);

	const settingRows = $derived.by((): [string, string][] => {
		const rows: [string, string][] = [];
		const settings = booking.settings;
		if (settings.whatsapp_number) {
			rows.push(['WhatsApp', settings.whatsapp_number]);
		}
		if (settings.payment_type) {
			rows.push(['Payment', paymentTypeLabels[settings.payment_type]]);
		}
		rows.push(['OTP path', OTP_PATH_LABELS[settings.otp_path ?? 'fresh']]);
		if (settings.phase_2_accelerator !== undefined) {
			rows.push(['Phase 2 accelerator', String(settings.phase_2_accelerator)]);
		}
		if (settings.qr_zoom !== undefined) {
			rows.push(['QR zoom', String(settings.qr_zoom)]);
		}
		if (settings.booking_alert_minutes !== undefined) {
			rows.push(['Alert before start', `${settings.booking_alert_minutes} minutes before start`]);
		}
		rows.push([
			'Ensure opened',
			settings.ensure_opened_minutes !== undefined
				? `${settings.ensure_opened_minutes} minutes before start`
				: 'Not set'
		]);
		return rows;
	});

	const paxCounts = $derived(
		(
			[
				['indian', 'Indian'],
				['foreigner', 'Foreigner'],
				['senior_citizen', 'Senior'],
				['student', 'Student'],
				['children', 'Child']
			] as const
		)
			.map(([key, label]) => ({ label, count: booking.pax_count[key] }))
			.filter((entry) => entry.count > 0)
	);

	const paxBreakdown = $derived(
		paxCounts.map((entry) => `${entry.count} ${entry.label}`).join(' · ')
	);

	function initials(name: string): string {
		return (
			name
				.trim()
				.split(/\s+/)
				.slice(0, 2)
				.map((part) => part.charAt(0).toUpperCase())
				.join('') || '?'
		);
	}
</script>

{#snippet sectionHeader(
	index: number,
	key: string,
	title: string,
	description: string,
	icon: typeof CalendarDaysIcon,
	editLabel: string
)}
	{@const Icon = icon}
	<header class="flex flex-wrap items-start justify-between gap-3 px-5 pt-5 pb-3 sm:px-6">
		<div class="flex items-start gap-3">
			<span
				aria-hidden="true"
				class="mt-0.5 grid size-6 shrink-0 place-items-center rounded-full border border-border/70 bg-background text-[11px] font-medium tabular-nums text-muted-foreground"
				>{index}</span
			>
			<div>
				<h4 id={`${key}-heading`} class="flex items-center gap-2 text-sm font-semibold">
					<Icon class="size-4 text-muted-foreground" aria-hidden="true" />
					{title}
				</h4>
				<p class="mt-0.5 text-xs text-muted-foreground">{description}</p>
			</div>
		</div>
		{#if editHref}
			<Button
				variant="ghost"
				size="sm"
				class="-mr-2 h-8 gap-1.5 px-2 text-muted-foreground"
				href={editHref}
				aria-label={editLabel}
			>
				<PencilIcon class="size-3.5" aria-hidden="true" />
				Edit
			</Button>
		{/if}
	</header>
{/snippet}

<div class="divide-y divide-border/60 overflow-hidden rounded-2xl border border-border/70">
	<section aria-labelledby="booking-heading">
		{@render sectionHeader(
			1,
			'booking',
			'Booking',
			'Agent, schedule and reservation type',
			CalendarDaysIcon,
			'Edit booking details'
		)}
		<div class="px-5 pb-5 sm:px-6">
			<dl class="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
				<div>
					<dt class="text-[11px] font-medium tracking-wide text-muted-foreground uppercase">
						Booking type
					</dt>
					<dd class="mt-1 text-sm font-medium">
						{booking.booking_type ? bookingTypeLabels[booking.booking_type] : 'Not set'}
					</dd>
				</div>
				<div>
					<dt class="text-[11px] font-medium tracking-wide text-muted-foreground uppercase">
						Scheduled
					</dt>
					<dd class="mt-1 text-sm font-medium tabular-nums">
						{formatIndiaDayTime(booking.scheduled_at)}
					</dd>
				</div>
				<div>
					<dt class="text-[11px] font-medium tracking-wide text-muted-foreground uppercase">
						Assigned agent
					</dt>
					<dd class="mt-1 text-sm font-medium">{agentName || 'Unassigned'}</dd>
				</div>
				<div>
					<dt class="text-[11px] font-medium tracking-wide text-muted-foreground uppercase">
						Created
					</dt>
					<dd class="mt-1 text-sm font-medium tabular-nums">
						{formatIndiaDayTime(booking.created_at)}
					</dd>
				</div>
				<div>
					<dt class="text-[11px] font-medium tracking-wide text-muted-foreground uppercase">
						Updated
					</dt>
					<dd class="mt-1 text-sm font-medium tabular-nums">
						{formatIndiaDayTime(booking.updated_at)}
					</dd>
				</div>
			</dl>
			{#if booking.agent_feedback}
				<div class="mt-5 border-t border-border/60 pt-4">
					<p class="text-[11px] font-medium tracking-wide text-muted-foreground uppercase">
						Agent feedback
					</p>
					<p class="mt-1 max-w-[70ch] whitespace-pre-wrap text-sm leading-relaxed">
						{booking.agent_feedback}
					</p>
				</div>
			{/if}
		</div>
	</section>

	<section aria-labelledby="stay-heading">
		{@render sectionHeader(
			2,
			'stay',
			'Stay',
			'Dates, rooms and property',
			BedDoubleIcon,
			'Edit stay details'
		)}
		<dl class="grid gap-4 px-5 pb-5 sm:grid-cols-2 sm:px-6 lg:grid-cols-5">
			<div class="sm:col-span-2">
				<dt class="text-[11px] font-medium tracking-wide text-muted-foreground uppercase">
					Stay dates
				</dt>
				<dd class="mt-1 flex flex-wrap items-center gap-2 text-sm font-medium">
					<span>{stayDatesLabel}</span>
					{#if stay.nights !== null && stay.nights > 0}
						<span class="rounded-full bg-primary/15 px-2 py-0.5 text-[11px] font-medium text-foreground"
							>{stay.nights} {stay.nights === 1 ? 'night' : 'nights'}</span
						>
					{/if}
				</dd>
			</div>
			<div>
				<dt class="text-[11px] font-medium tracking-wide text-muted-foreground uppercase">
					Rooms
				</dt>
				<dd class="mt-1 text-sm">
					{booking.details.room_count}
					{booking.details.room_count === 1 ? 'room' : 'rooms'}
				</dd>
			</div>
			<div>
				<dt class="text-[11px] font-medium tracking-wide text-muted-foreground uppercase">
					Stay
				</dt>
				<dd class="mt-1 text-sm break-words">{booking.details.stay_name}</dd>
			</div>
			<div>
				<dt class="text-[11px] font-medium tracking-wide text-muted-foreground uppercase">
					Room
				</dt>
				<dd class="mt-1 text-sm break-words">{booking.details.room_name}</dd>
			</div>
		</dl>
	</section>

	<section aria-labelledby="passengers-heading">
		{@render sectionHeader(
			3,
			'passengers',
			'Passengers',
			'Roster, identity and documents',
			UsersIcon,
			'Edit passengers'
		)}
		<div class="px-5 pb-5 sm:px-6">
			<div class="flex flex-wrap items-baseline gap-x-2 gap-y-1 pb-4">
				<p class="text-sm font-medium">
					{booking.passengers.length}
					{booking.passengers.length === 1 ? 'passenger' : 'passengers'}
				</p>
				{#if paxBreakdown !== ''}
					<p class="text-xs text-muted-foreground">{paxBreakdown}</p>
				{/if}
			</div>
			{#if booking.passengers.length > 0}
				<div class="grid gap-3">
					{#each booking.passengers as passenger (passenger.id)}
						<article class="rounded-xl border border-border/60 bg-muted/10 p-4 sm:p-5">
							<div class="flex flex-wrap items-start justify-between gap-3">
								<div class="flex min-w-0 items-center gap-3">
									<span
										aria-hidden="true"
										class="grid size-10 shrink-0 place-items-center rounded-full bg-secondary text-xs font-semibold tracking-wide text-secondary-foreground uppercase"
									>
										{initials(passenger.name)}
									</span>
									<div class="min-w-0">
										<p class="truncate text-base font-semibold">{passenger.name}</p>
										<p class="mt-0.5 text-xs text-muted-foreground">
											{genderLabels[passenger.gender]} · {passenger.age} years ·
											{passenger.nationality}
										</p>
									</div>
								</div>
								<Badge variant="secondary"
									>{paxCategoryLabels[passenger.pax_category]}</Badge
								>
							</div>
							<dl class="mt-4 grid gap-3 sm:grid-cols-2 sm:gap-6">
								<div>
									<dt
										class="text-[11px] font-medium tracking-wide text-muted-foreground uppercase"
									>
										Tourist type
									</dt>
									<dd class="mt-1 text-sm">
										{touristTypeLabels[passenger.tourist_type]}
									</dd>
								</div>
								<div>
									<dt
										class="text-[11px] font-medium tracking-wide text-muted-foreground uppercase"
									>
										Identity
									</dt>
									<dd class="mt-1 text-sm">{idTypeLabels[passenger.id_type]}</dd>
								</div>
							</dl>
							{#if passengerActions}
								<div class="mt-4 flex flex-col items-start gap-2 border-t border-border/60 pt-4">
									{@render passengerActions(passenger)}
								</div>
							{/if}
						</article>
					{/each}
				</div>
			{:else}
				<p class="rounded-xl border border-dashed p-6 text-center text-sm text-muted-foreground">
					No passengers recorded.
				</p>
			{/if}
		</div>
	</section>

	{#if settingRows.length > 0}
		<section aria-labelledby="settings-heading">
			{@render sectionHeader(
				4,
				'settings',
				'Settings',
				'Messaging, payment and lead settings',
				SlidersHorizontalIcon,
				'Edit settings'
			)}
			<dl class="grid gap-4 px-5 pb-5 sm:grid-cols-2 sm:px-6">
				{#each settingRows as [label, value] (label)}
					<div>
						<dt class="text-[11px] font-medium tracking-wide text-muted-foreground uppercase">
							{label}
						</dt>
						<dd class="mt-1 text-sm font-medium break-words tabular-nums">{value}</dd>
					</div>
				{/each}
			</dl>
		</section>
	{/if}
</div>
