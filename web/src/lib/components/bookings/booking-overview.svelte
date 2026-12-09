<script lang="ts">
	import type { Snippet } from 'svelte';
	import {
		genderLabels,
		idTypeLabels,
		paxCategoryLabels,
		paymentTypeLabels,
		touristTypeLabels
	} from '#lib/booking.js';
	import { formatIndiaDayTime } from '#lib/format.js';
	import * as Card from '#lib/components/ui/card/index.js';
	import type { BookingDetail, PassengerSummary } from '#lib/types.js';
	import BookingStatusBadge from './booking-status-badge.svelte';

	let {
		booking,
		agentName,
		passengerActions
	}: {
		booking: BookingDetail;
		agentName?: string | null;
		passengerActions?: Snippet<[PassengerSummary]>;
	} = $props();

	const settingRows = $derived.by((): [string, string][] => {
		const rows: [string, string][] = [];
		const settings = booking.settings;
		if (settings.whatsapp_number) {
			rows.push(['WhatsApp', settings.whatsapp_number]);
		}
		if (settings.payment_type) {
			rows.push(['Payment', paymentTypeLabels[settings.payment_type]]);
		}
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
</script>

<div class="grid gap-4 lg:grid-cols-2">
	<Card.Root>
		<Card.Header>
			<Card.Title>Booking</Card.Title>
		</Card.Header>
		<Card.Content class="space-y-2 text-sm">
			<div class="flex items-center justify-between gap-2 border-b pb-2">
				<span class="text-muted-foreground">Status</span>
				<BookingStatusBadge status={booking.status} />
			</div>
			<div class="flex items-center justify-between gap-2 border-b pb-2">
				<span class="text-muted-foreground">Scheduled</span>
				<span class="text-right">{formatIndiaDayTime(booking.scheduled_at)}</span>
			</div>
			<div class="flex items-center justify-between gap-2 border-b pb-2">
				<span class="text-muted-foreground">Assigned agent</span>
				<span class="text-right">{agentName || 'Unassigned'}</span>
			</div>
			<div class="flex items-center justify-between gap-2 border-b pb-2">
				<span class="text-muted-foreground">Reference</span>
				<span class="text-right font-mono text-xs">{booking.id}</span>
			</div>
			<div class="flex items-center justify-between gap-2">
				<span class="text-muted-foreground">Revision</span>
				<span>{booking.config_revision}</span>
			</div>
		</Card.Content>
	</Card.Root>

	<Card.Root>
		<Card.Header>
			<Card.Title>Stay</Card.Title>
		</Card.Header>
		<Card.Content class="space-y-2 text-sm">
			<div class="flex items-center justify-between gap-2 border-b pb-2">
				<span class="text-muted-foreground">Check-in</span>
				<span>{booking.details.check_in}</span>
			</div>
			<div class="flex items-center justify-between gap-2 border-b pb-2">
				<span class="text-muted-foreground">Check-out</span>
				<span>{booking.details.check_out}</span>
			</div>
			<div class="flex items-center justify-between gap-2 border-b pb-2">
				<span class="text-muted-foreground">Rooms</span>
				<span>{booking.details.room_count}</span>
			</div>
			<div class="flex items-center justify-between gap-2 border-b pb-2">
				<span class="text-muted-foreground">Stay</span>
				<span class="text-right">{booking.details.stay_name}</span>
			</div>
			<div class="flex items-center justify-between gap-2">
				<span class="text-muted-foreground">Room</span>
				<span class="text-right">{booking.details.room_name}</span>
			</div>
		</Card.Content>
	</Card.Root>

	{#if settingRows.length > 0}
		<Card.Root>
			<Card.Header>
				<Card.Title>Settings</Card.Title>
			</Card.Header>
			<Card.Content class="space-y-2 text-sm">
				{#each settingRows as [label, value] (label)}
					<div class="flex items-center justify-between gap-2 border-b pb-2 last:border-b-0 last:pb-0">
						<span class="text-muted-foreground">{label}</span>
						<span class="text-right">{value}</span>
					</div>
				{/each}
			</Card.Content>
		</Card.Root>
	{/if}

	{#if booking.agent_feedback}
		<Card.Root>
			<Card.Header>
				<Card.Title>Agent feedback</Card.Title>
			</Card.Header>
			<Card.Content>
				<p class="whitespace-pre-wrap text-sm">{booking.agent_feedback}</p>
			</Card.Content>
		</Card.Root>
	{/if}
</div>

<Card.Root class="mt-4">
	<Card.Header>
		<Card.Title>Passengers</Card.Title>
		<Card.Description>
			{booking.passengers.length} in the roster · {booking.pax_count.indian} Indian ·
			{booking.pax_count.foreigner} foreign · {booking.pax_count.senior_citizen} senior ·
			{booking.pax_count.student} student · {booking.pax_count.children} child
		</Card.Description>
	</Card.Header>
	<Card.Content class="space-y-3">
		{#each booking.passengers as passenger (passenger.id)}
			<article class="rounded-lg border p-3">
				<div class="flex flex-wrap items-baseline justify-between gap-2">
					<h3 class="font-medium">{passenger.position}. {passenger.name}</h3>
					<span class="text-xs text-muted-foreground">
						{genderLabels[passenger.gender]} · {passenger.age} years · {paxCategoryLabels[passenger.pax_category]}
					</span>
				</div>
				<p class="mt-1 text-sm text-muted-foreground">
					{passenger.nationality} · {touristTypeLabels[passenger.tourist_type]} · {idTypeLabels[passenger.id_type]}
					· documents {passenger.documents.front ? 'front' : '—'} / {passenger.documents.back ? 'back' : '—'}
				</p>
				{#if passengerActions}
					<div class="mt-2 flex flex-wrap items-center gap-2">
						{@render passengerActions(passenger)}
					</div>
				{/if}
			</article>
		{:else}
			<p class="text-sm text-muted-foreground">No passengers recorded.</p>
		{/each}
	</Card.Content>
</Card.Root>
