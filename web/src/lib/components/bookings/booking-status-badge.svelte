<script lang="ts">
	import { Badge, type BadgeVariant } from '#lib/components/ui/badge/index.js';
	import { bookingStatusLabels } from '#lib/booking.js';
	import type { BookingStatus } from '#lib/types.js';

	let { status }: { status: BookingStatus } = $props();

	const variant = $derived<BadgeVariant>(
		status === 'FAILED'
			? 'destructive'
			: status === 'PERMIT'
				? 'default'
				: status === 'CREATED'
					? 'outline'
					: 'secondary'
	);
</script>

<Badge {variant}>{bookingStatusLabels[status]}</Badge>
