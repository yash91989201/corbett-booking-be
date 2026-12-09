<script lang="ts">
	import { api, ApiError } from '#lib/api.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { idTypeLabels } from '#lib/booking.js';
	import type { PassengerIdentity } from '#lib/types.js';

	let { bookingId, passengerId }: { bookingId: string; passengerId: string } = $props();

	let value = $state('');
	let error = $state('');
	let busy = $state(false);

	async function reveal() {
		busy = true;
		error = '';
		try {
			const answer = await api.get<PassengerIdentity>(
				`/api/v1/bookings/${encodeURIComponent(bookingId)}/passengers/${encodeURIComponent(passengerId)}/identity`
			);
			value = answer.id_value
				? `${idTypeLabels[answer.id_type]}: ${answer.id_value}`
				: 'Not recorded';
		} catch (cause) {
			if (cause instanceof ApiError && cause.status === 404) {
				value = 'Not recorded';
			} else {
				error =
					cause instanceof ApiError ? cause.message : 'The identity could not be read.';
			}
		} finally {
			busy = false;
		}
	}

	function hide() {
		value = '';
		error = '';
	}
</script>

<div class="flex flex-wrap items-center gap-2">
	{#if value}
		<span class="text-sm">{value}</span>
		<Button variant="ghost" size="xs" onclick={hide}>Hide identity</Button>
	{:else}
		<Button variant="outline" size="xs" disabled={busy} onclick={reveal}>
			{busy ? 'Loading…' : 'Show identity'}
		</Button>
	{/if}
	{#if error}
		<span class="text-xs text-destructive">{error}</span>
	{/if}
</div>
