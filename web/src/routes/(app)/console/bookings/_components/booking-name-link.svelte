<script lang="ts">
	import { cn } from '#lib/utils.js';
	import type { BookingSummary } from '#lib/types.js';

	let {
		booking,
		class: className
	}: { booking: BookingSummary; class?: string } = $props();
</script>

<a
	href={`/console/bookings/${encodeURIComponent(booking.id)}`}
	class={cn('font-medium underline-offset-4 hover:underline', className)}
>
	{booking.name}
</a>
