<script lang="ts">
	import { formatPaise } from '#lib/booking.js';
	import { formatIndiaDayTime } from '#lib/format.js';
	import * as Card from '#lib/components/ui/card/index.js';
	import type { BookingResult } from '#lib/types.js';

	let { result }: { result: BookingResult } = $props();
</script>

<Card.Root>
	<Card.Header>
		<Card.Title>Result</Card.Title>
		<Card.Description>Completed {formatIndiaDayTime(result.created_at)}</Card.Description>
	</Card.Header>
	<Card.Content class="space-y-3 text-sm">
		<div class="flex items-center justify-between border-b pb-3">
			<span class="text-muted-foreground">Amount</span>
			<span class="font-medium">{formatPaise(result.amount_paise)}</span>
		</div>
		<div class="flex flex-wrap gap-2">
			<a
				class="text-primary underline-offset-4 hover:underline"
				href={result.redirect_url}
				target="_blank"
				rel="noreferrer">Open result</a
			>
			<a
				class="text-primary underline-offset-4 hover:underline"
				href={result.permit_pdf_url}
				target="_blank"
				rel="noreferrer">Open permit PDF</a
			>
		</div>
	</Card.Content>
</Card.Root>
