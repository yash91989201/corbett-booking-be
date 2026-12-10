<script lang="ts">
	import type { Snippet } from 'svelte';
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
	import * as Avatar from '#lib/components/ui/avatar/index.js';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import * as Card from '#lib/components/ui/card/index.js';
	import * as Item from '#lib/components/ui/item/index.js';
	import { Separator } from '#lib/components/ui/separator/index.js';
	import type { BookingDetail, PassengerSummary } from '#lib/types.js';

	let {
		booking,
		agentName,
		passengerActions
	}: {
		booking: BookingDetail;
		agentName?: string | null;
		passengerActions?: Snippet<[PassengerSummary]>;
	} = $props();

	const dayFormat = new Intl.DateTimeFormat('en-IN', {
		day: 'numeric',
		month: 'short',
		year: 'numeric'
	});
	const weekdayFormat = new Intl.DateTimeFormat('en-IN', { weekday: 'long' });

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
		if (settings.auto_trigger_start_at) {
			rows.push(['Trigger start', formatIndiaDayTime(settings.auto_trigger_start_at)]);
		}
		if (settings.auto_trigger_end_at) {
			rows.push(['Trigger end', formatIndiaDayTime(settings.auto_trigger_end_at)]);
		}
		if (settings.booking_alert_minutes !== undefined) {
			rows.push(['Alert before start', `${settings.booking_alert_minutes} minutes`]);
		}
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

<div class="space-y-6">
	<Card.Root>
		<Card.Content class="space-y-6">
			<div class="grid gap-5 sm:grid-cols-[1fr_auto_1fr] sm:items-center sm:gap-8">
				<div>
					<p class="text-xs font-medium tracking-[0.14em] text-muted-foreground uppercase">
						Check-in
					</p>
					<p class="mt-1.5 text-2xl font-semibold tracking-tight tabular-nums">
						{stay.checkIn ? dayFormat.format(stay.checkIn) : booking.details.check_in}
					</p>
					<p class="text-sm text-muted-foreground">
						{stay.checkIn ? weekdayFormat.format(stay.checkIn) : ''}
					</p>
				</div>

				<div class="flex items-center gap-3">
					<span class="h-px flex-1 bg-border"></span>
					<Badge variant="secondary" class="shrink-0 tabular-nums">
						{stay.nights ?? '—'} {stay.nights === 1 ? 'night' : 'nights'}
					</Badge>
					<span class="h-px flex-1 bg-border"></span>
				</div>

				<div class="sm:text-right">
					<p class="text-xs font-medium tracking-[0.14em] text-muted-foreground uppercase">
						Check-out
					</p>
					<p class="mt-1.5 text-2xl font-semibold tracking-tight tabular-nums">
						{stay.checkOut ? dayFormat.format(stay.checkOut) : booking.details.check_out}
					</p>
					<p class="text-sm text-muted-foreground">
						{stay.checkOut ? weekdayFormat.format(stay.checkOut) : ''}
					</p>
				</div>
			</div>

			<Separator />

			<dl class="grid grid-cols-2 gap-x-6 gap-y-4 sm:grid-cols-3">
				<div>
					<dt class="text-xs text-muted-foreground">Stay</dt>
					<dd class="mt-0.5 text-sm font-medium">{booking.details.stay_name}</dd>
				</div>
				<div>
					<dt class="text-xs text-muted-foreground">Room</dt>
					<dd class="mt-0.5 text-sm font-medium">{booking.details.room_name}</dd>
				</div>
				<div>
					<dt class="text-xs text-muted-foreground">Rooms</dt>
					<dd class="mt-0.5 text-sm font-medium tabular-nums">{booking.details.room_count}</dd>
				</div>
			</dl>
		</Card.Content>
	</Card.Root>

	<div class="grid gap-4 lg:grid-cols-2">
		<Card.Root>
			<Card.Header>
				<Card.Title>Booking</Card.Title>
				<Card.Description>Schedule and ownership</Card.Description>
			</Card.Header>
			<Card.Content>
				<dl class="space-y-4">
					<div class="flex flex-wrap items-baseline justify-between gap-x-6 gap-y-1">
						<dt class="text-xs text-muted-foreground">Booking type</dt>
						<dd class="text-sm font-medium">{booking.booking_type ? bookingTypeLabels[booking.booking_type] : 'Not set'}</dd>
					</div>
					<div class="flex flex-wrap items-baseline justify-between gap-x-6 gap-y-1">
						<dt class="text-xs text-muted-foreground">Scheduled</dt>
						<dd class="text-sm font-medium tabular-nums">
							{formatIndiaDayTime(booking.scheduled_at)}
						</dd>
					</div>
					<div class="flex flex-wrap items-baseline justify-between gap-x-6 gap-y-1">
						<dt class="text-xs text-muted-foreground">Assigned agent</dt>
						<dd class="text-sm font-medium">{agentName || 'Unassigned'}</dd>
					</div>
					<div class="flex flex-wrap items-baseline justify-between gap-x-6 gap-y-1">
						<dt class="text-xs text-muted-foreground">Created</dt>
						<dd class="text-sm font-medium tabular-nums">
							{formatIndiaDayTime(booking.created_at)}
						</dd>
					</div>
					<div class="flex flex-wrap items-baseline justify-between gap-x-6 gap-y-1">
						<dt class="text-xs text-muted-foreground">Updated</dt>
						<dd class="text-sm font-medium tabular-nums">
							{formatIndiaDayTime(booking.updated_at)}
						</dd>
					</div>
				</dl>
			</Card.Content>
		</Card.Root>

		{#if settingRows.length > 0}
			<Card.Root>
				<Card.Header>
					<Card.Title>Automation settings</Card.Title>
					<Card.Description>Messaging, payment and trigger configuration</Card.Description>
				</Card.Header>
				<Card.Content>
					<dl class="grid gap-x-8 gap-y-4 sm:grid-cols-2">
						{#each settingRows as [label, value] (label)}
							<div>
								<dt class="text-xs text-muted-foreground">{label}</dt>
								<dd class="mt-0.5 text-sm font-medium break-words tabular-nums">{value}</dd>
							</div>
						{/each}
					</dl>
				</Card.Content>
			</Card.Root>
		{/if}
	</div>

	{#if booking.agent_feedback}
		<Card.Root>
			<Card.Header>
				<Card.Title>Agent feedback</Card.Title>
			</Card.Header>
			<Card.Content>
				<p class="max-w-[70ch] whitespace-pre-wrap text-sm leading-relaxed">
					{booking.agent_feedback}
				</p>
			</Card.Content>
		</Card.Root>
	{/if}

	<section class="space-y-3">
		<div class="flex flex-wrap items-baseline gap-x-3 gap-y-2">
			<h2 class="font-heading text-base font-medium">Passengers</h2>
			<p class="text-sm text-muted-foreground">{booking.passengers.length} in the roster</p>
			{#if paxCounts.length > 0}
				<div class="flex flex-wrap gap-1.5">
					{#each paxCounts as entry (entry.label)}
						<Badge variant="outline" class="tabular-nums">
							{entry.count} {entry.label}
						</Badge>
					{/each}
				</div>
			{/if}
		</div>

		{#if booking.passengers.length > 0}
			<Item.Group role="list" class="gap-0 divide-y divide-border overflow-hidden rounded-3xl border">
				{#each booking.passengers as passenger (passenger.id)}
					<Item.Root role="listitem" class="items-start gap-4 px-5 py-4">
						<Avatar.Root aria-hidden="true" class="mt-0.5">
							<Avatar.Fallback class="text-xs font-medium">
								{initials(passenger.name)}
							</Avatar.Fallback>
						</Avatar.Root>
						<Item.Content class="gap-1.5">
							<div class="flex flex-wrap items-center gap-x-2 gap-y-1">
								<span class="text-xs tabular-nums text-muted-foreground">
									{passenger.position}
								</span>
								<h3 class="text-sm font-medium">{passenger.name}</h3>
								<Badge variant="secondary">{paxCategoryLabels[passenger.pax_category]}</Badge>
								<span class="text-xs text-muted-foreground">
									{genderLabels[passenger.gender]} · {passenger.age} years
								</span>
							</div>
							<Item.Description class="text-sm text-muted-foreground">
								{passenger.nationality} · {touristTypeLabels[passenger.tourist_type]} ·
								{idTypeLabels[passenger.id_type]}
							</Item.Description>
							{#if passengerActions}
								<div class="flex flex-col items-start gap-2 pt-1">
									{@render passengerActions(passenger)}
								</div>
							{/if}
						</Item.Content>
					</Item.Root>
				{/each}
			</Item.Group>
		{:else}
			<p class="rounded-3xl border border-dashed p-6 text-center text-sm text-muted-foreground">
				No passengers recorded.
			</p>
		{/if}
	</section>
</div>
