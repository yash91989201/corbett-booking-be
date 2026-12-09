<script lang="ts">
	import { onMount } from 'svelte';
	import { api, ApiError } from '#lib/api.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { formatIndiaDayTime } from '#lib/format.js';
	import type { BookingRunLog, BookingRunLogList } from '#lib/types.js';

	let { bookingId }: { bookingId: string } = $props();

	let items = $state<BookingRunLog[]>([]);
	let cursor = $state<string | null>(null);
	let loading = $state(false);
	let error = $state('');

	async function load(more = false) {
		if (loading) {
			return;
		}
		loading = true;
		error = '';
		try {
			const answer = await api.get<BookingRunLogList>(
				`/api/v1/bookings/${encodeURIComponent(bookingId)}/logs`,
				{ query: { limit: 50, cursor: more ? (cursor ?? undefined) : undefined } }
			);
			items = more ? [...items, ...answer.items] : answer.items;
			cursor = answer.next_cursor;
		} catch (cause) {
			error = cause instanceof ApiError ? cause.message : 'Run logs could not be loaded.';
		} finally {
			loading = false;
		}
	}

	onMount(() => {
		void load();
	});
</script>

<div class="space-y-3">
	{#if error}
		<div class="flex flex-wrap items-center justify-between gap-3 rounded-lg border p-4">
			<p class="text-sm text-destructive">{error}</p>
			<Button variant="outline" size="sm" onclick={() => load(items.length > 0)}>Retry</Button>
		</div>
	{:else if !loading && items.length === 0}
		<p class="rounded-lg border border-dashed p-6 text-center text-sm text-muted-foreground">
			No automation steps recorded yet.
		</p>
	{/if}

	{#if items.length > 0}
		<ol class="space-y-2">
			{#each items as entry (entry.id)}
				<li class="rounded-lg border p-3 text-sm">
					<div class="flex flex-wrap items-baseline justify-between gap-2">
						<span class="font-medium">{entry.phase} · {entry.step}</span>
						<time class="text-xs text-muted-foreground"
							>{formatIndiaDayTime(entry.created_at)}</time
						>
					</div>
					<p class="mt-1 text-muted-foreground">
						{entry.outcome} · {entry.duration_ms} ms · {entry.event_id}
					</p>
				</li>
			{/each}
		</ol>
	{/if}

	{#if cursor}
		<Button variant="outline" size="sm" disabled={loading} onclick={() => load(true)}>
			{loading ? 'Loading…' : 'Load newer steps'}
		</Button>
	{:else if loading}
		<p class="text-sm text-muted-foreground">Loading…</p>
	{/if}
</div>
