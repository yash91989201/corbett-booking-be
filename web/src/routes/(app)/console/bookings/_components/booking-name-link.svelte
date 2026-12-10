<script lang="ts">
	import { cn } from '#lib/utils.js';
	import BookingKindBadge from '#lib/components/bookings/booking-kind-badge.svelte';
	import type { BookingSummary } from '#lib/types.js';

	let {
		booking,
		class: className
	}: { booking: BookingSummary; class?: string } = $props();
</script>

<a
	href={`/console/bookings/${encodeURIComponent(booking.id)}`}
	class={cn('flex items-center gap-2 font-medium underline-offset-4 hover:underline', className)}
>
	<span>{booking.name}</span>
	<BookingKindBadge kind={booking.kind} />
</a>
